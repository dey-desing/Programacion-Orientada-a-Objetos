/*
@autor: Dayana Yaselga
@fecha: 05/01/2026
@descripcion: Ejemplo de la introduccion del lenguaje Go
*/

// llamado al paque inicial de go para convertir el archivo en un ejecutable
package main

// llamado a las librerias necesiarias para el programa
// el modulo fmt permite utilizar las funciones basica de entrada y salida
import (
	"fmt"
)

// funcion principal del programa main()

func main() {
	fmt.Println("Bienvenidos a la primera clase de Go - UIDE 2026")

	// para declarar variables tenemos dos formas: utilizando la palabra var nombreVariable tipoDato = valor
	// nombreVariable := valor - reconocer automaticamente el tipo de dato a almacenar
	// const PI = 3.1416
	// tipos de datos: enteros, decimales, cadenas de texto, booleanos(verdadero o falso, true o false)
	var numeroEntero int = 10
	numeroDecimal := 20.5
	texto := "Bienvenidos a POO"
	activo := true

	// utilizar el modulo fmt para presentar y capturar datos
	fmt.Print("Valor de numero entero: ", numeroEntero)
	fmt.Println("Valor decimal: ", numeroDecimal)
	fmt.Println("Valor de texto: ", texto)
	fmt.Println("Valor booleano: ", activo)

	// capturar datos desde el teclado>:
	var nombre string
	fmt.Println("Hola, Cómo te llamas?: ")
	fmt.Scanln(&nombre)
	fmt.Println("Hola, bienvenido a POO", nombre)

	// operadores aritmeticos + - * / %
	// operadores de asignacion = += -= *= /= a++ b--
	a := 100
	b := 80
	suma := a + b
	resta := a - b
	multiplicacion := a * b
	division := a / b
	resto := a % b

	// operadores de comparacion ==, >, <, >=, <=, !=
	igual := a == b
	mayor := a > b
	menor := a < b
	mayorIgual := a >= b
	menorIgual := a <= b
	diferente := a != b

	// operadores logicos and &, or ||, not !

	and := a > b && b < a
	or := a > b || b < a
	not := !a

	// estructuras de control if, else, else if
	if a > b {
		fmt.Println("a es mayor que b")
	} else if a < b {
		fmt.Println("a es menor que b")
	} else {
		fmt.Println("a es igual que b")
	}
}
