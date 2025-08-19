package main

import (
	"flag"
	"fmt"
	"os"

	utils "github.com/epyon0/goUtils"
)

//https://www.nayuki.io/page/creating-a-qr-code-step-by-step

var debug *bool
var file *string
var ec *int

func main() {
	var data []byte
	var err error
	var pipe bool
	var version int

	debug = flag.Bool("v", false, "Enable verbose output")
	file = flag.String("f", "", "File to read if not using STDIN")
	ec = flag.Int("e", 1, "Error correction: 1=LOW, 2=MEDIUM, 3=QUARTILE, 4=HIGH")
	flag.Parse()

	pipe, err = utils.IsPipe()
	utils.Er(err)

	utils.Debug(fmt.Sprintf("Input pipe detected: [%t]", pipe), *debug)
	if pipe {
		data, err = utils.ReadPipe()
		utils.Er(err)
		utils.Debug(fmt.Sprintf("%s", data), *debug)
	} else {
		utils.Debug(fmt.Sprintf("Reading from file: [%s]", *file), *debug)
		data, err = os.ReadFile(*file)
		utils.Er(err)
		/*
			fh, err := os.Open(file)
			utils.Er(err)
			defer fh.Close()

			scanner := bufio.NewScanner(fh)
		*/
	}
	utils.Debug(fmt.Sprintf("Data: [\n%s\n]", utils.WalkByteSlice(data)), *debug)
	utils.Debug(fmt.Sprintf("Data Length: %d B", len(data)), *debug)

	// find lowest usable QR version
	switch *ec {
	case 1:
		utils.Debug("Error Correction: LOW", *debug)
		switch {
		case len(data) < 20:
			version = 1
		case len(data) < 35:
			version = 2
		case len(data) < 56:
			version = 3
		case len(data) < 81:
			version = 4
		case len(data) < 109:
			version = 5
		case len(data) < 137:
			version = 6
		case len(data) < 157:
			version = 7
		case len(data) < 195:
			version = 8
		case len(data) < 233:
			version = 9
		case len(data) < 275:
			version = 10
		case len(data) < 325:
			version = 11
		case len(data) < 371:
			version = 12
		case len(data) < 429:
			version = 13
		case len(data) < 462:
			version = 14
		case len(data) < 524:
			version = 15
		case len(data) < 590:
			version = 16
		case len(data) < 648:
			version = 17
		case len(data) < 722:
			version = 18
		case len(data) < 796:
			version = 19
		case len(data) < 862:
			version = 20
		case len(data) < 933:
			version = 21
		case len(data) < 1007:
			version = 22
		case len(data) < 1095:
			version = 23
		case len(data) < 1175:
			version = 24
		case len(data) < 1277:
			version = 25
		case len(data) < 1371:
			version = 26
		case len(data) < 1469:
			version = 27
		case len(data) < 1532:
			version = 28
		case len(data) < 1632:
			version = 29
		case len(data) < 1736:
			version = 30
		case len(data) < 1844:
			version = 31
		case len(data) < 1956:
			version = 32
		case len(data) < 2072:
			version = 33
		case len(data) < 2192:
			version = 34
		case len(data) < 2307:
			version = 35
		case len(data) < 2435:
			version = 36
		case len(data) < 2567:
			version = 37
		case len(data) < 2703:
			version = 38
		case len(data) < 2813:
			version = 39
		case len(data) < 2957:
			version = 40
		default:
			utils.Er(fmt.Errorf("Input data too large"))
		}
	case 2:
		utils.Debug("Error Correction: MEDIUM", *debug)
		switch {
		case len(data) < 17:
			version = 1
		case len(data) < 29:
			version = 2
		case len(data) < 45:
			version = 3
		case len(data) < 65:
			version = 4
		case len(data) < 87:
			version = 5
		case len(data) < 109:
			version = 6
		case len(data) < 125:
			version = 7
		case len(data) < 155:
			version = 8
		case len(data) < 183:
			version = 9
		case len(data) < 217:
			version = 10
		case len(data) < 255:
			version = 11
		case len(data) < 291:
			version = 12
		case len(data) < 335:
			version = 13
		case len(data) < 366:
			version = 14
		case len(data) < 416:
			version = 15
		case len(data) < 454:
			version = 16
		case len(data) < 508:
			version = 17
		case len(data) < 564:
			version = 18
		case len(data) < 628:
			version = 19
		case len(data) < 670:
			version = 20
		case len(data) < 715:
			version = 21
		case len(data) < 783:
			version = 22
		case len(data) < 861:
			version = 23
		case len(data) < 915:
			version = 24
		case len(data) < 1001:
			version = 25
		case len(data) < 1063:
			version = 26
		case len(data) < 1129:
			version = 27
		case len(data) < 1194:
			version = 28
		case len(data) < 1268:
			version = 29
		case len(data) < 1374:
			version = 30
		case len(data) < 1456:
			version = 31
		case len(data) < 1542:
			version = 32
		case len(data) < 1632:
			version = 33
		case len(data) < 1726:
			version = 34
		case len(data) < 1813:
			version = 35
		case len(data) < 1915:
			version = 36
		case len(data) < 1993:
			version = 37
		case len(data) < 2103:
			version = 38
		case len(data) < 2217:
			version = 39
		case len(data) < 2335:
			version = 40
		default:
			utils.Er(fmt.Errorf("Input data too large"))
		}
	case 3:
		utils.Debug("Error Correction: QUARTILE", *debug)
		switch {
		case len(data) < 14:
			version = 1
		case len(data) < 23:
			version = 2
		case len(data) < 35:
			version = 3
		case len(data) < 49:
			version = 4
		case len(data) < 63:
			version = 5
		case len(data) < 77:
			version = 6
		case len(data) < 89:
			version = 7
		case len(data) < 111:
			version = 8
		case len(data) < 133:
			version = 9
		case len(data) < 155:
			version = 10
		case len(data) < 181:
			version = 11
		case len(data) < 207:
			version = 12
		case len(data) < 245:
			version = 13
		case len(data) < 262:
			version = 14
		case len(data) < 296:
			version = 15
		case len(data) < 326:
			version = 16
		case len(data) < 368:
			version = 17
		case len(data) < 398:
			version = 18
		case len(data) < 446:
			version = 19
		case len(data) < 486:
			version = 20
		case len(data) < 513:
			version = 21
		case len(data) < 569:
			version = 22
		case len(data) < 615:
			version = 23
		case len(data) < 665:
			version = 24
		case len(data) < 719:
			version = 25
		case len(data) < 755:
			version = 26
		case len(data) < 809:
			version = 27
		case len(data) < 872:
			version = 28
		case len(data) < 912:
			version = 29
		case len(data) < 986:
			version = 30
		case len(data) < 1034:
			version = 31
		case len(data) < 1116:
			version = 32
		case len(data) < 1172:
			version = 33
		case len(data) < 1232:
			version = 34
		case len(data) < 1287:
			version = 35
		case len(data) < 1355:
			version = 36
		case len(data) < 1427:
			version = 37
		case len(data) < 1503:
			version = 38
		case len(data) < 1583:
			version = 39
		case len(data) < 1667:
			version = 40
		default:
			utils.Er(fmt.Errorf("Input data too large"))
		}
	case 4:
		utils.Debug("Error Correction: HIGH", *debug)
		switch {
		case len(data) < 10:
			version = 1
		case len(data) < 17:
			version = 2
		case len(data) < 27:
			version = 3
		case len(data) < 37:
			version = 4
		case len(data) < 47:
			version = 5
		case len(data) < 61:
			version = 6
		case len(data) < 67:
			version = 7
		case len(data) < 87:
			version = 8
		case len(data) < 101:
			version = 9
		case len(data) < 123:
			version = 10
		case len(data) < 141:
			version = 11
		case len(data) < 159:
			version = 12
		case len(data) < 181:
			version = 13
		case len(data) < 198:
			version = 14
		case len(data) < 224:
			version = 15
		case len(data) < 254:
			version = 16
		case len(data) < 284:
			version = 17
		case len(data) < 314:
			version = 18
		case len(data) < 342:
			version = 19
		case len(data) < 386:
			version = 20
		case len(data) < 407:
			version = 21
		case len(data) < 443:
			version = 22
		case len(data) < 465:
			version = 23
		case len(data) < 515:
			version = 24
		case len(data) < 539:
			version = 25
		case len(data) < 597:
			version = 26
		case len(data) < 629:
			version = 27
		case len(data) < 662:
			version = 28
		case len(data) < 702:
			version = 29
		case len(data) < 746:
			version = 30
		case len(data) < 794:
			version = 31
		case len(data) < 846:
			version = 32
		case len(data) < 902:
			version = 33
		case len(data) < 962:
			version = 34
		case len(data) < 987:
			version = 35
		case len(data) < 1055:
			version = 36
		case len(data) < 1097:
			version = 37
		case len(data) < 1143:
			version = 38
		case len(data) < 1223:
			version = 39
		case len(data) < 1277:
			version = 40
		default:
			utils.Er(fmt.Errorf("Input data too large"))
		}
	default:
		utils.Er(fmt.Errorf("Invalid QR Version: %d", version))
		return
	}

	utils.Debug(fmt.Sprintf("QR Version: %d", version), *debug)
}
