package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"strings"
)

type DB struct {
	store *os.File
	index map[string]int64
}

func main() {
	s, err := os.OpenFile(os.Args[1], os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	db := DB{store: s, index: map[string]int64{}}
	if err := db.rebuild(); err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("tinykv> ")
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			fmt.Print("tinykv> ")
			continue
		}
		switch fields[0] {
		case "q":
			return

		case "s":
			if len(fields) != 3 {
				fmt.Println("Invalid (s)et, format: 's [key] [value]'")
			} else {
				db.set([]byte(fields[1]), []byte(fields[2]))
			}

		case "g":
			if len(fields) != 2 {
				fmt.Println("Invalid (g)et, format: 'g [key]'")
			} else {
				val, err := db.get([]byte(fields[1]))
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
				} else if val != nil {
					fmt.Println(string(val))
				}
			}

		case "d":
			if len(fields) != 2 {
				fmt.Println("Invalid (d)elete, format: 'd [key]'")
			} else {
				if err := db.del([]byte(fields[1])); err != nil {
					fmt.Fprintln(os.Stderr, err)
				}
			}

		default:
			fmt.Fprintln(os.Stderr, "?:", fields[0])
		}
		fmt.Print("tinykv> ")
	}
}

// set the value for a certain key. Writes to a binary file, and stores the
// offset in the index map.
func (db *DB) set(k, v []byte) error {
	info, err := db.store.Stat()
	if err != nil {
		return err
	}
	offset := info.Size()

	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, uint32(len(k)))
	binary.Write(&buf, binary.LittleEndian, uint32(len(v)))
	buf.Write(k)
	buf.Write(v)
	if _, err := db.store.Write(buf.Bytes()); err != nil {
		return err
	}

	db.index[string(k)] = offset

	return nil
}

// get the value at a key. Offsets are found in the index.
func (db *DB) get(k []byte) ([]byte, error) {
	offset, ok := db.index[string(k)]
	if !ok {
		return nil, nil // TODO: not found error
	}
	header := make([]byte, 8)
	if _, err := db.store.ReadAt(header, offset); err != nil {
		return nil, err
	}
	keyLen := binary.LittleEndian.Uint32(header[0:4])
	valLen := binary.LittleEndian.Uint32(header[4:8])

	val := make([]byte, valLen)
	if _, err := db.store.ReadAt(val, offset+8+int64(keyLen)); err != nil {
		return nil, err
	}
	return val, nil
}

// tombstone marks a deleted key in the log: valLen == tombstone, no value bytes.
const tombstone uint32 = 0xFFFFFFFF

// del writes a tombstone to the log and removes the key from the index.
func (db *DB) del(k []byte) error {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, uint32(len(k)))
	binary.Write(&buf, binary.LittleEndian, tombstone)
	buf.Write(k)
	if _, err := db.store.Write(buf.Bytes()); err != nil {
		return err
	}
	delete(db.index, string(k))
	return nil
}

// rebuild scans the log from the start and rebuilds the in-memory index.
func (db *DB) rebuild() error {
	var offset int64
	header := make([]byte, 8)
	for {
		n, err := db.store.ReadAt(header, offset)
		if n == 0 {
			return nil
		}
		if err != nil && n < 8 {
			return err
		}
		keyLen := binary.LittleEndian.Uint32(header[0:4])
		valLen := binary.LittleEndian.Uint32(header[4:8])
		key := make([]byte, keyLen)
		if _, err := db.store.ReadAt(key, offset+8); err != nil {
			return err
		}
		if valLen == tombstone {
			delete(db.index, string(key))
			offset += 8 + int64(keyLen)
		} else {
			db.index[string(key)] = offset
			offset += 8 + int64(keyLen) + int64(valLen)
		}
	}
}
