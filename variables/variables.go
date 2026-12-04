package variables

import ("fmt" 
       )

       
// Category	            Types
// Integer	            int, int8, int16, int32, int64
// Unsigned	            uint, uint8, uint16, uint32, uint64
// Decimal	            float32, float64
// Text	            s   tring
// Boolean	            bool
// Complex	            complex64, complex128
// Byte	                byte
// Unicode character	rune

var name string = "voo"
const pi float64 = 3.14


func PrintVariables() {
    // name := true
    // fmt.Printf("%T\n", name)
    // fmt.Println(reflect.TypeOf(name))
    const lo float64 = 1.22

    

    fmt.Println(lo)
    fmt.Println(name)
    fmt.Println(pi)

    var a uint8 = 255
    a += 1
    fmt.Println(a)


}