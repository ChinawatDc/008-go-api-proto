# go-api-proto — Protocol Buffers (.proto) with Go (Detailed)

โปรเจกต์นี้สอนการใช้งาน **Protocol Buffers (.proto)** สำหรับ Go แบบละเอียด:
- ออกแบบ schema ด้วย `.proto`
- วางโครงสร้างโฟลเดอร์ให้เหมาะกับ production
- generate Go code ด้วย `protoc`
- ใช้งานจริงใน Go (serialize/deserialize)
- best practices: versioning, package/go_package, compatibility

> NOTE: บทนี้โฟกัสที่ Proto schema + code generation (ยังไม่รวม gRPC)

---

## 1) Prerequisites

### 1.1 ติดตั้ง Protocol Buffers Compiler (protoc)
```bash
protoc --version
```

macOS:
```bash
brew install protobuf
```

Ubuntu/Debian:
```bash
sudo apt-get install -y protobuf-compiler
```

### 1.2 ติดตั้ง Go plugin
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
```

---

## 2) Project Structure

```text
go-api-proto/
  proto/
    orgchart/
      v1/
        orgchart.proto
  gen/
    go/
  main.go
  go.mod
  Makefile
  README.md
```

แนวคิด production:
- proto แยกจาก code
- มี version (v1) ตั้งแต่แรก
- generated code ห้ามแก้มือ

---

## 3) Initialize Go Module

```bash
go mod init github.com/ChinawatDc/go-api-proto
go get google.golang.org/protobuf@latest
```

---

## 4) Example Proto File

```proto
syntax = "proto3";

package orgchart.v1;

option go_package = "github.com/ChinawatDc/go-api-proto/gen/go/orgchart/v1;orgchartv1";

enum PositionLevel {
  POSITION_LEVEL_UNSPECIFIED = 0;
  POSITION_LEVEL_TOP = 1;
  POSITION_LEVEL_MIDDLE = 2;
  POSITION_LEVEL_STAFF = 3;
}

message OrganizationNode {
  int64 row_id = 1;
  int64 position_id = 2;
  string positions_name = 3;
  int64 upper_id = 4;
  string employee_name = 5;
  PositionLevel level = 6;
  repeated OrganizationNode children = 7;
}
```

---

## 5) Generate Go Code

```bash
protoc   -I proto   --go_out=gen/go   --go_opt=paths=source_relative   proto/orgchart/v1/orgchart.proto
```

หรือใช้ Makefile:
```bash
make proto
```

---

## 6) Using Proto in Go

```go
root := &orgchartv1.OrganizationNode{
  RowId: 1001,
  PositionsName: "นายกองค์การบริหารส่วนจังหวัด",
}
```

Serialize:
```go
data, _ := proto.Marshal(root)
```

Deserialize:
```go
var out orgchartv1.OrganizationNode
proto.Unmarshal(data, &out)
```

---

## 7) Best Practices

- ห้ามเปลี่ยน field number หลังใช้งานจริง
- เพิ่ม field ใหม่ได้ แต่ต้องใช้หมายเลขใหม่
- enum ต้องมีค่า *_UNSPECIFIED = 0
- ถ้า breaking change → สร้าง v2

---

## 8) Next Step

- go-api-grpc
- go-api-grpc-gateway
- validation + CI/CD

---

MIT License
# 008-go-api-proto
