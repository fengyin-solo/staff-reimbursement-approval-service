# Bug reproduction

## Bug

Memory-store read methods expose pointers owned by the store. A caller can change later reads and concurrent readers can race through those shared pointers.

## Trigger

Run `go test -race ./internal/store -run 'Test(Read|List)MethodsKeepStoredRecordsPrivate|TestConcurrentReadsDoNotShareStoredPointer' -count=20` from the repository root.

## Error

The isolation checks report values such as `stored value = "李四", want "张三"`; the concurrent check emits the Go race detector warning in the buggy environment.
