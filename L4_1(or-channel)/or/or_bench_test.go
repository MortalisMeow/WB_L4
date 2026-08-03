package or

import (
	"testing"
)

func BenchmarkOr_SingleChannel(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ch := make(chan interface{})
		close(ch)
		<-Or(ch)
	}
}

func BenchmarkOr_TwoChannels(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ch1 := make(chan interface{})
		ch2 := make(chan interface{})
		go func() { close(ch1) }()
		<-Or(ch1, ch2)
	}
}

func BenchmarkOr_FiveChannels(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ch1 := make(chan interface{})
		ch2 := make(chan interface{})
		ch3 := make(chan interface{})
		ch4 := make(chan interface{})
		ch5 := make(chan interface{})

		go func() { close(ch3) }()
		<-Or(ch1, ch2, ch3, ch4, ch5)
	}
}

func BenchmarkOr_TenChannels(b *testing.B) {
	channels := make([]chan interface{}, 10)
	doneChannels := make([]<-chan interface{}, 10)

	for i := 0; i < 10; i++ {
		channels[i] = make(chan interface{})
		doneChannels[i] = channels[i]
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		go func() { close(channels[5]) }()
		<-Or(doneChannels...)
	}
}
