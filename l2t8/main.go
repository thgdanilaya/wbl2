package l2t8

import (
	"fmt"
	"github.com/beevik/ntp"
	"os"
	"time"
)

const ntpServer = "pool.ntp.org"

func main() {
	t, err := ntp.Time(ntpServer)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Printf("Time: %v\n", t.Format(time.RFC3339Nano))
}
