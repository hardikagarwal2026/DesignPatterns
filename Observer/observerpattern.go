package main

import "fmt"

// publisher andsubscriber interface
//if anybody wants to be, must implements this interfaces
type PublisherBhaishab interface{
	Register(subscriber subscriberBhaishab)
	NotifyAll(msg string)
}
type SubscriberBhaishab interface{
	ReactToPublisherBhaishab(msg string)
}


//publisherbhaishab implementing PublisherBhaishab interface
type publisherBhaishab struct{
	subscribers []SubscriberBhaishab
}
func GetNewpublisherBhaishab() *publisherBhaishab{
	return &publisherBhaishab{make([]SubscriberBhaishab, 0)}
}
func(p *publisherBhaishab) Register(subscriber SubscriberBhaishab){
	p.subscribers = append(p.subscribers, subscriber)
}
func(p *publisherBhaishab)NotifyAll(msg string){
	for _, subscriber := range p.subscribers{
		fmt.Println("Publisher sending message")
		subscriber.ReactToPublisherBhaishab(msg)   //calling method od subscriber so that they can react on receinving the message
	}
}



//subscriberBhaishab implementing SubscriberBhaishab interface
type subscriberBhaishab struct{
	ID int
}
func GetNewsubscriberBhaishab(id int) *subscriberBhaishab{
	return &subscriberBhaishab{ID: id}
}
func(s *subscriberBhaishab)ReactToPublisherBhaishab(msg string){
	fmt.Printf("Subscriber %d received message: %s\n", s.ID, msg)
}


func main(){
	p := GetNewpublisherBhaishab()
	s1 := GetNewsubscriberBhaishab(1)
	s2 := GetNewsubscriberBhaishab(2)

	// registering all ther subsrcibers
	p.Register(s1)
	p.Register(s2)

	//it notifies to all the subscribers in the subscribers list
	p.NotifyAll("Hi there, message from publisher")
}


