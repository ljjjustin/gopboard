package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework Foundation
#import <Foundation/Foundation.h>
#import <AppKit/AppKit.h>

void copyToClipboard(const char* text) {
    @autoreleasepool {
        NSString* str = [NSString stringWithUTF8String:text];
        NSPasteboard* pb = [NSPasteboard generalPasteboard];
        [pb clearContents];
        [pb setString:str forType:NSPasteboardTypeString];
    }
}
*/
import "C"

import (
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"unsafe"
)

func copyToClipboard(text string) {
	cstr := C.CString(text)
	defer C.free(unsafe.Pointer(cstr))
	C.copyToClipboard(cstr)
}

func handleConnection(conn net.Conn, queue chan string) {
	defer conn.Close()

	data, err := io.ReadAll(conn)
	if err != nil {
		return
	}

	text := strings.TrimRight(string(data), "\r\n")
	if text != "" {
		queue <- text
	}
}

func main() {
	log.Println("gopboard starting...")

	listener, err := net.Listen("tcp", "127.0.0.1:22222")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	queue := make(chan string, 10)

	// 串行写剪贴板
	go func() {
		for text := range queue {
			copyToClipboard(text)
			log.Printf("copied: %d bytes\n", len(text))
		}
	}()

	// 优雅退出
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sigs
		log.Println("shutting down")
		listener.Close()
		os.Exit(0)
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go handleConnection(conn, queue)
	}
}
