# Design Patterns in Go

This repository represents my comprehensive exploration and implementation of fundamental design patterns using the Go programming language. This collection demonstrates not just theoretical knowledge, but practical, production-ready implementations that solve real-world software engineering challenges.

## Understanding Design Patterns in Modern Software Development

Design patterns represent proven solutions to recurring problems in software design. They are not just code templates, but architectural blueprints that promote code reusability, maintainability, and scalability. In today's complex software ecosystems, understanding these patterns is crucial for building robust, enterprise-grade applications.

The patterns implemented in this repository address core challenges in software architecture: object creation, behavior modification, communication between components, and resource management. Each implementation includes detailed explanations, practical use cases, and demonstrates Go-specific idioms and best practices.

## Comprehensive Pattern Implementations

### 1. Factory Pattern Family
*Location: `Factory/`*

The Factory pattern family addresses the fundamental challenge of object creation in a flexible and maintainable way. I've implemented three distinct variations, each serving different architectural needs:

**Simple Factory Pattern** (`simplefactory.go`):
This implementation demonstrates the most straightforward approach to object creation. The ShapeFactory function acts as a centralized creator that takes a string parameter and returns the appropriate shape object. This pattern is ideal for scenarios with a limited, well-defined set of object types. The implementation showcases Go's interface-based polymorphism, where both Circle and Rectangle implement the Shape interface, allowing for uniform treatment of different shape types.

The key advantage here is the encapsulation of object creation logic. Clients don't need to know the specific constructors or initialization details of individual shape types. This separation of concerns makes the code more maintainable and follows the Single Responsibility Principle.

**Factory Method Pattern** (`factorymethod.go`):
This implementation represents a more sophisticated approach to object creation. I've built a logistics system that demonstrates the Factory Method pattern through the Logistics interface and its concrete implementations (RoadTransport and SeaTransport). Each factory is responsible for creating a specific type of transport object.

The brilliance of this pattern lies in its extensibility. To add a new transport type (like AirTransport), you simply create a new factory that implements the Logistics interface. The existing code remains unchanged, demonstrating the Open/Closed Principle - open for extension, closed for modification. This pattern is particularly valuable in enterprise applications where new product types are frequently added.

**Payment Factory Pattern** (`paymentfactory.go`):
This implementation showcases the Factory pattern in a real-world e-commerce context. The payment processing system handles multiple payment methods (UPI, Card, Net Banking) through a unified interface. The getPaymentMethod function acts as the factory, creating appropriate payment objects based on the method string.

This implementation demonstrates several important concepts: interface-based design, error handling, and the practical application of factory patterns in financial systems. The pattern allows for easy addition of new payment methods without modifying existing code, which is crucial in payment systems where new payment gateways are frequently integrated.

### 2. Decorator Pattern
*Location: `Decorator/`*

The Decorator pattern provides a flexible alternative to subclassing for extending functionality. My implementation uses a coffee customization system to demonstrate this pattern's power and elegance.

The core of this implementation is the Coffee interface, which defines the contract for all coffee types. The BasicCoffee and SpecialCoffee structs represent the base objects that can be decorated. The CoffeeDecorator struct serves as the base decorator, embedding a Coffee interface and delegating calls to the wrapped object.

The concrete decorators (MilkDecorator and SugarDecorator) extend the base decorator and add their specific functionality. Each decorator modifies both the cost and description of the coffee, demonstrating how decorators can enhance multiple aspects of an object's behavior.

The pattern's strength lies in its composability. You can combine multiple decorators (milk + sugar) and the final object will have the combined behavior of all applied decorators. This is achieved through Go's struct embedding, which allows decorators to wrap other decorators, creating a chain of functionality.

This implementation is particularly relevant in modern applications where you need to add cross-cutting concerns like logging, caching, or authentication to existing objects without modifying their core implementation.

### 3. Observer Pattern
*Location: `Observer/`*

The Observer pattern establishes a one-to-many dependency between objects, where state changes in one object automatically notify all dependent objects. My implementation demonstrates this pattern through a publisher-subscriber messaging system.

The PublisherBhaishab interface defines the contract for publishers, requiring implementations to support subscriber registration and message broadcasting. The SubscriberBhaishab interface defines how subscribers should react to messages. This interface-based design ensures loose coupling between publishers and subscribers.

The publisherBhaishab struct maintains a slice of subscribers and provides methods for registration and notification. The NotifyAll method iterates through all registered subscribers and calls their ReactToPublisherBhaishab method, ensuring all subscribers are informed of state changes.

The subscriberBhaishab struct implements the subscriber interface and demonstrates how individual subscribers can react to messages. Each subscriber has a unique ID, allowing for personalized message handling.

This pattern is fundamental to event-driven architectures, microservices communication, and reactive programming paradigms. It's particularly valuable in distributed systems where components need to react to changes in other parts of the system.

### 4. Singleton Pattern
*Location: `Singelton/`*

The Singleton pattern ensures that a class has only one instance and provides global access to that instance. I've implemented multiple approaches to demonstrate different trade-offs in thread safety, performance, and complexity.

**Thread-Safe Singleton with sync.Once** (`singleton.go`):
This implementation uses Go's sync.Once primitive, which guarantees that a function is executed exactly once, even across multiple goroutines. The GetInstance function uses once.Do to ensure the ConfigManager is created only once, regardless of how many goroutines call GetInstance simultaneously.

The ConfigManager struct includes methods for setting and getting configuration values, demonstrating a practical use case for the Singleton pattern. This approach is preferred in Go because sync.Once is optimized for this exact use case and provides better performance than mutex-based approaches.

**Mutex-Based Singleton** (`singelton1.go`):
This implementation demonstrates the double-checked locking pattern using sync.Mutex. The getInstance function first checks if the instance exists without acquiring the lock, then acquires the lock for a second check before creating the instance. This approach minimizes lock contention while ensuring thread safety.

The implementation includes detailed logging to demonstrate when instances are created, making it easier to understand the pattern's behavior during concurrent access.

**Concurrent Testing Implementation** (`singelton0.go`):
This implementation focuses on testing the Singleton pattern under concurrent conditions. It uses sync.WaitGroup to coordinate multiple goroutines that simultaneously attempt to create singleton instances. This demonstrates how the pattern behaves under high concurrency and validates the thread safety of the implementation.

The Singleton pattern is crucial for managing shared resources like database connections, configuration managers, logging systems, and caching mechanisms. These implementations show how to correctly implement the pattern in Go while maintaining thread safety and performance.

## Technical Implementation Details

### Concurrency and Thread Safety
All implementations prioritize thread safety, leveraging Go's built-in concurrency primitives. The use of sync.Once, sync.Mutex, and goroutines demonstrates understanding of Go's concurrency model and its application in real-world scenarios.

### Interface-Based Design
Every pattern implementation relies heavily on Go's interface system, promoting loose coupling and testability. Interfaces define contracts that implementations must follow, enabling polymorphism and making the code more flexible and maintainable.


## Practical Applications and Business Value

### Factory Patterns in Enterprise Systems
Factory patterns are essential in enterprise applications where object creation logic is complex and frequently changes. They enable dependency injection frameworks, support plugin architectures, and facilitate testing through mock object creation.

### Decorator Pattern in Middleware Systems
The Decorator pattern is fundamental to middleware systems in web frameworks, where you need to add functionality like authentication, logging, or caching to HTTP handlers without modifying the core handler logic.

### Observer Pattern in Event-Driven Architectures
Modern microservices architectures rely heavily on event-driven communication, where the Observer pattern enables loose coupling between services. This pattern is crucial for implementing event sourcing, CQRS, and reactive systems.

### Singleton Pattern in Resource Management
The Singleton pattern is essential for managing shared resources like database connection pools, configuration managers, and logging systems. Proper implementation ensures resource efficiency and prevents resource leaks.

## Running the Implementations

Each pattern implementation is self-contained and can be executed independently:

```bash
# Navigate to the desired pattern directory
cd Factory/
go run simplefactory.go

# Run multiple implementations
go run *.go
```

Each file includes a main function that demonstrates the pattern's usage with practical examples, making it easy to understand the pattern's behavior and benefits.

## Demonstrating Technical Proficiency

### Software Architecture Understanding
The implementations show understanding of fundamental software architecture principles: separation of concerns, dependency inversion, open/closed principle, and interface segregation. Each pattern is implemented with these principles in mind.

## Conclusion

This repository demonstrates not just knowledge of design patterns, but the ability to implement them effectively in a modern programming language. The implementations show understanding of both theoretical concepts and practical applications, making them valuable resources for both learning and production use.

The patterns implemented here form the foundation of scalable, maintainable software systems. Understanding and applying these patterns correctly is essential for building enterprise-grade applications that can evolve and scale with changing requirements.
