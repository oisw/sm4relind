package _internal

/*
Source: https://github.com/SequentMicrosystems/4relind-rpi/tree/main/src
*/

const (
	UnixDevice = "/dev/i2c-1"

	RELAY8_OUTPORT_REG_ADD byte = 0x01

	RELAY_CH_NR_MIN byte = 1
	RELAY_CH_NR_MAX byte = 4

	RELAY8_CFG_REG_ADD byte = 0x03

	RELAY8_HW_I2C_BASE_ADD           byte = 0x38
	RELAY8_HW_I2C_ALTERNATE_BASE_ADD byte = 0x20
	SLAVE_OWN_ADDRESS_BASE           byte = 0x0e // slave cpu cart type
)

const (
	I2C_MEM_RELAY_VAL byte = iota
	I2C_MEM_RELAY_SET
	I2C_MEM_RELAY_CLR
	I2C_MEM_DIG_IN
	I2C_MEM_AC_IN
	I2C_MEM_LED_VAL
	I2C_MEM_LED_SET
	I2C_MEM_LED_CLR
	I2C_MEM_LED_MODE
	I2C_MEM_EDGE_ENABLE
	I2C_MEM_ENC_ENABLE
	I2C_MEM_SCAN_FREQ
)

const (
	I2C_MEM_REVISION_HW_MAJOR_ADD byte = 0x78 + iota
	I2C_MEM_REVISION_HW_MINOR_ADD
	I2C_MEM_REVISION_MAJOR_ADD
	I2C_MEM_REVISION_MINOR_ADD
)
