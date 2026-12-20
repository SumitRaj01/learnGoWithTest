package main

import "fmt"

// const englishHelloPrefix = "Hello, "
// const spanish = "Spanish"
// const spanishHelloPrefix = "Hola, "
// const hindi ="Hindi"
// const hindiHelloPrefix ="Namaste, "
// const french="French"
// const frenchHelloPrefix="Bonjour, "

const (
	spanish = "Spanish"
	french = "French"
	hindi ="Hindi"
	spanishHelloPrefix = "Hola, "
	frenchHelloPrefix="Bonjour, "
	hindiHelloPrefix ="Namaste, "
	englishHelloPrefix = "Hello, "
)

func Hello(name string, language string) string {
	if name == ""{
		name = "World"
	}
	return greetingPrefix(language) + name
}

	func greetingPrefix(language string) (prefix string){

	switch language {
	case spanish:
		prefix = spanishHelloPrefix
	case hindi:
		prefix = hindiHelloPrefix
	case french:
		prefix = frenchHelloPrefix	
	default: 
		prefix = englishHelloPrefix			
	}
	return 
}
	// if language == spanish{
	// 	return spanishHelloPrefix + name
	// }
	// if language == hindi{
	// 	return hindiHelloPrefix + name
	// }
	// if language==french{
	// 	return frenchHelloPrefix +
	// 	name
	// }


func main() {
	fmt.Println(Hello("world", "Spanish"))
}