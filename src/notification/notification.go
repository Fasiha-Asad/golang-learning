package notification
import (
	"fmt"
	"golang/src/user"
)

func Notify() {
	name:=user.GetUser()
	fmt.Println(name)
}