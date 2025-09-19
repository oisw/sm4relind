package sm4relind

import (
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/oisw/sm4relind/_internal"
	i2c "github.com/swdee/go-i2c"
)

type devError string

func (e devError) Error() string { return string(e) }

const (
	ErrOpenI2CDevice devError = "failed to open I2C device"
	ErrUnknownDevice devError = "failed to determine device type"
	ErrInvalidStack  devError = "invalid stack number [0..7]"
)

type Device struct {
	dev         *i2c.Options
	hw          byte
	cardTypeCPU bool
	retries     int
	retryDelay  time.Duration
	logger      *slog.Logger
}

type opts func(d *Device) error

// WithLogger turns on logging into using specified slog.Logger instance
func WithLogger(logger *slog.Logger) opts {
	return func(d *Device) error {
		if logger == nil {
			return fmt.Errorf("logger can't be nil")
		}
		d.logger = logger.With(slog.String("module", "sm4relind"))
		return nil
	}
}

// WithRetry overwrites number of retries when write into board fails
func WithRetry(retry int) opts {
	return func(d *Device) error {
		if retry < 0 {
			return fmt.Errorf("invalid retry value %d", retry)
		}
		d.retries = retry
		return nil
	}
}

// NewDevice created instance of board on the specified stack level.
func NewDevice(stack byte, opts ...opts) (*Device, error) {
	if stack > 7 {
		return nil, fmt.Errorf("stack number %d: %w", stack, ErrInvalidStack)
	}

	d := &Device{
		logger:     slog.New(slog.NewTextHandler(io.Discard, nil)), // no logs by default
		retries:    3,
		retryDelay: time.Millisecond * 100,
	}

	for _, opt := range opts {
		if err := opt(d); err != nil {
			return nil, fmt.Errorf("setup device: %w", err)
		}
	}

	err := d.identifyDevice(stack)
	if err != nil {
		return nil, err
	}
	return d, nil
}

// Close closes I2C connection
func (d *Device) Close() error {
	if d.dev == nil {
		return nil
	}
	err := d.dev.Close()
	d.dev = nil
	return err
}

// identifyDevice using try-and-fail method determines hw type of the board
func (d *Device) identifyDevice(stack uint8) error {

	type hwCfg struct {
		addr        byte
		reg         byte
		cardTypeCPU bool
	}

	hws := []hwCfg{
		{(_internal.RELAY8_HW_I2C_BASE_ADD + stack) ^ 0x07, _internal.RELAY8_CFG_REG_ADD, false},
		{(_internal.RELAY8_HW_I2C_ALTERNATE_BASE_ADD + stack) ^ 0x07, _internal.RELAY8_CFG_REG_ADD, false},
		{_internal.SLAVE_OWN_ADDRESS_BASE + stack, _internal.I2C_MEM_REVISION_MAJOR_ADD, true},
	}

	var hw hwCfg
	for _, hw = range hws {
		lg := d.logger.With(hexbyte("addr", hw.addr), hexbyte("reg", hw.reg))

		i2cDevice, err := i2c.New(hw.addr, _internal.UnixDevice)
		if err != nil {
			lg.Debug("failed to open I2C device")
			return fmt.Errorf("%w: %w", ErrOpenI2CDevice, err)
		}
		val, err := i2cDevice.ReadRegU8(hw.reg)
		if err != nil {
			lg.Debug("failed to read device type register", slog.String("err", err.Error()))
			i2cDevice.Close()
			continue
		}

		lg.Info("successfully read device type register",
			hexbyte("value", val), hexbyte("hw", hw.addr), slog.Bool("cardTypeCPU", hw.cardTypeCPU))
		d.dev = i2cDevice
		d.cardTypeCPU = hw.cardTypeCPU
		d.hw = val
		return nil
	}

	return ErrUnknownDevice
}

// Read reads state of the HAT and returns a bitmap of the relay states. Only lower four bits are used
func (d *Device) Read() (byte, error) {
	reg := d.regAddr()
	lg := d.logger.With(hexbyte("reg", reg))
	val, err := d.dev.ReadRegU8(reg)
	if err != nil {
		lg.Debug("failed to read register value", slog.String("err", err.Error()))
		return 0, err
	}
	if d.cardTypeCPU {
		return val, nil
	}

	res := byte(0)
	for i := 0; i < int(_internal.RELAY_CH_NR_MAX); i++ {
		if val&(0x10<<uint(i)) != 0 {
			res += 1 << i
		}
	}
	return val, nil
}

// Write writes a new relays state. Lower nibble from the state value is used to encode relay states. Method
// verifies the written state and retries the writing if read value is different.
func (d *Device) Write(state byte) error {

	if state&0xF0 != 0 {
		return fmt.Errorf("invalid state (only lower four bites can be set): %#02x", state)
	}

	val := d.encodeState(state)
	reg := d.regAddr()
	lg := d.logger.With(hexbyte("reg", reg), hexbyte("state", state), hexbyte("value", val))

	var (
		err     error
		attempt int
	)
	for {
		lg = lg.With(slog.Int("attempt", attempt+1))
		err = d.dev.WriteRegU8(d.regAddr(), val)
		if err == nil {
			lg.Debug("successfully written value")

			newState, readErr := d.Read()
			if readErr != nil {
				return fmt.Errorf("can't read a new state: %w", readErr)
			}

			if newState == state {
				lg.Info("new state written, value verified")
				return nil
			}

			lg.Debug("written value not verified", hexbyte("current", newState))
		} else {
			lg.Debug("failed to write register", slog.String("err", err.Error()))
		}
		if attempt >= d.retries {
			break
		}
		time.Sleep(d.retryDelay)
	}

	return err
}

// encodeState encodes lower nibble of state byte according to type of hardware
func (d *Device) encodeState(state byte) byte {
	val := byte(0)
	if d.cardTypeCPU {
		val = state & 0x0F
	} else {
		for i := 0; i < int(_internal.RELAY_CH_NR_MAX); i++ {
			if state&(0x01<<uint(i)) != 0 {
				val += 0x10 << i
			}
		}
	}
	return val
}

func (d *Device) regAddr() byte {
	if d.cardTypeCPU {
		return _internal.I2C_MEM_RELAY_VAL
	}
	return _internal.RELAY8_OUTPORT_REG_ADD
}

// hexbyte is a helper to format hexa values for slog logger
func hexbyte(name string, b byte) slog.Attr {
	return slog.Attr{
		Key:   name,
		Value: slog.StringValue(fmt.Sprintf("%#02x", b)),
	}
}
