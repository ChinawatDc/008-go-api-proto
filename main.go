package main

import (
	"fmt"
	"log"

	orgchartv1 "github.com/ChinawatDc/go-api-proto/gen/go/orgchart/v1"
	"google.golang.org/protobuf/proto"
)

func main() {
	// 1) Create message in Go (เหมือนสร้าง struct)
	root := &orgchartv1.OrganizationNode{
		RowId:         1001,
		PositionId:    10,
		PositionsName: "นายกองค์การบริหารส่วนจังหวัด",
		UpperId:       0,
		EmployeeName:  "สมชาย ตัวอย่าง",
		Level:         orgchartv1.PositionLevel_POSITION_LEVEL_TOP,
		Children: []*orgchartv1.OrganizationNode{
			{
				RowId:         1002,
				PositionId:    11,
				PositionsName: "รองนายก",
				UpperId:       1001,
				EmployeeName:  "สมหญิง ตัวอย่าง",
				Level:         orgchartv1.PositionLevel_POSITION_LEVEL_MIDDLE,
			},
		},
	}

	// 2) Serialize (binary)
	b, err := proto.Marshal(root)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("binary size:", len(b))

	// 3) Deserialize (binary -> message)
	var decoded orgchartv1.OrganizationNode
	if err := proto.Unmarshal(b, &decoded); err != nil {
		log.Fatal(err)
	}

	fmt.Println("decoded:")
	fmt.Println(" row_id:", decoded.RowId)
	fmt.Println(" positions_name:", decoded.PositionsName)
	fmt.Println(" children:", len(decoded.Children))
}
