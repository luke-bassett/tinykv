A small, log-structured KV store written in Go. Modeled after the "Hash Indexes" section in Chapter 3 of Designing Data Intensive Applications, page 72. Writes go to an append-only log, a hash map indexes the latest offset per-key.

Example:
```
tinykv ./log 
> s foo bar
> g foo
bar
> d foo
> g foo       # no output
> s foo baz
> g foo
baz
```
