package enum

type Enum int

const (
	success Enum = iota + 1_00
	failed
	otherStr longText = "very very very long text"
	cancelled
)

type uint16Enum uint16

const (
	zero uint16Enum = iota
	one
	two
	three
	four
	five
	six
	seven
	eight
	nine
	ten
)

type Custom struct {
	ID      int       `sql:",pk"`
	Str     longText  `sql:"text"`
	IntEnum Enum      `sql:"int_enum"`
	StrEnum longText  `sql:"str_enum"`
	PtrInt  *Enum     `sql:"ptr_int_enum"`
	PtrStr  *longText `sql:"ptr_str_enum"`
	priv    int
	Status  string `sql:"-"`
	Uint16  uint16Enum
	Num     uint16
}

type (
	smallText string
	longText  string
)
