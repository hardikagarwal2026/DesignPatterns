package main

import "fmt"

// Transport interface:
// Think of this as the "contract" for all vehicles.
// If something is a Transport, it MUST have a Deliver() method.
type Transport interface {
	Deliver()
}

// Truck type:
// This is one type of Transport. It knows how to Deliver by road.
type Truck struct{}

// Deliver for Truck:
// What a truck does when asked to deliver.
func (t Truck) Deliver() {
	fmt.Println("Truck is running")
}

// Ship type:
// Another kind of Transport. It delivers by sea.
type Ship struct{}

// Deliver for Ship:
// What a ship does when asked to deliver.
func (s Ship) Deliver() {
	fmt.Println("Ship is sailing...")
}

// Logistics interface:
// This is like a "factory blueprint".
// Anything that calls itself Logistics must be able to CreateTransport().
type Logistics interface {
	CreateTransport() Transport
}

// RoadTransport type:
// A factory that knows how to create trucks.
type RoadTransport struct{}

// CreateTransport for RoadTransport:
// Makes and returns a Truck (but as a Transport interface).
func (RoadTransport) CreateTransport() Transport {
	return Truck{}
}

// SeaTransport type:
// A factory that knows how to create ships.
type SeaTransport struct{}

// CreateTransport for SeaTransport:
// Makes and returns a Ship (but as a Transport interface).
func (SeaTransport) CreateTransport() Transport {
	return Ship{}
}

func main() {
	// First, let's use the road factory to get a truck.
	var logistics1 Logistics = RoadTransport{}
	transport1 := logistics1.CreateTransport()
	transport1.Deliver() // Truck starts delivering

	// Now, let's use the sea factory to get a ship.
	var logistics2 Logistics = SeaTransport{}
	transport2 := logistics2.CreateTransport()
	transport2.Deliver() // Ship starts delivering
}

/*
Quick mental map:
1. Transport = "what all delivery vehicles must be able to do" (Deliver).
2. Truck & Ship = two different delivery styles.
3. Logistics = "factories that make delivery vehicles".
4. RoadTransport & SeaTransport = factories that make Trucks and Ships.
5. main() = asks factories for vehicles and tells them to deliver,
            without caring which kind they are.

Why it's cool:
- You can add new vehicle types later (e.g., Plane) without touching existing code.
- Your main logic never changes — it just works with Transport.
*/
