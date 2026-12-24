CONSTRUCTORS--
A constructor is a function used to create and initialize an object. 
Returns a pointer to a struct 

METHODS--
It is a function with a receiver.
Use a method when the behavior directly reads or modifies a struct's fieldsNote-
If a method only reads fields and never writes, the receiver can be a copy(value receiver).
If a method modifies the struct, the receiver MUST be a pointer.

INTERFACE--
An interface defines a set of behaviors that a type must provide.
Talks about "what" the type should do, not "how".

IMPLEMENTATION--
talks about the "how" .
Interfaces are implemented implicitly.(no need to type implements)
If a type has every method required by an interface, it automatically satisfies that interface

CHANNELS-
A channel allows goroutines to communicate with each other. (A goroutine is a lightweight unit of concurrent execution managed by the Go runtime.)

GO.SUM and GO.MOD--
go.mod says "What dependencies and versions does this project use?"

go.sum stores cryptographic hashes (checksums) for every dependency version listed in go.mod. Whenever you or CI run go test or go build, Go verifies downloaded packages against go.sum to ensure reproducibility and protect against tampered packages.

