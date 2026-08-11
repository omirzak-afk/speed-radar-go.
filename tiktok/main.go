package main

import "fmt"
type Car struct{
	Plate string
	Speed int
}

func (c *Car) CheckSpeed (limit int){
	if c.Speed > limit {
		pr := c.Speed-limit
		fmt.Printf("🚨 ШТРАФ: Превышение на %d км/ч! Машина: %s\n",pr,c.Plate)
	}else {
		fmt.Printf("✅ Скорость в норме (%d км/ч). Машина: %s\n",c.Speed,c.Plate)
	}
}
func main(){

car1 := Car{Plate:"777 AAA 02", Speed: 80 }
car2 := Car{Plate:"747 AGA 02", Speed: 40 }

car1.CheckSpeed(60)
car2.CheckSpeed(60)
}












// "🚨 ШТРАФ: Превышение на %d км/ч! Машина: %s\n"

// "✅ Скорость в норме (%d км/ч). Машина: %s\n"

// "777 AAA 02"
// "747 AGA 02"