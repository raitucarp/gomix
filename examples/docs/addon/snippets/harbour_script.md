Ask the timetable for the next sailing:

```go
next := timetable.After(time.Now())
fmt.Println("Next ferry:", next.Leaves)
```
