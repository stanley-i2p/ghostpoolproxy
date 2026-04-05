package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/elazarl/goproxy"
	
	"github.com/go-i2p/go-sam-go/stream"
	"github.com/go-i2p/go-sam-go/common"
	"github.com/go-i2p/i2pkeys"
)

type Proxy struct {
	identities map[string]*stream.StreamSession
	mu         sync.Mutex
	keyPool    chan i2pkeys.I2PKeys
}

func (p *Proxy) fillKeyPool() {
	tempSam, err := common.NewSAM("127.0.0.1:7656")
	if err != nil {
		log.Fatal("Pool failed: ", err)
	}
	for {
		keys, err := tempSam.NewKeys()
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}
		p.keyPool <- keys
		fmt.Printf("\r[Pool] Keys Ready: %d/10   ", len(p.keyPool))
	}
}

func (p *Proxy) GetSession(host string) (*stream.StreamSession, error) {
	p.mu.Lock()
	if sess, ok := p.identities[host]; ok {
		p.mu.Unlock()
		return sess, nil
	}
	p.mu.Unlock()

	keys := <-p.keyPool
	newCtrlConn, err := common.NewSAM("127.0.0.1:7656")
	if err != nil {
		return nil, err
	}

	sessionID := fmt.Sprintf("proxy-%s-%s", host, time.Now().Format("15-04-05"))
	sess, err := stream.NewStreamSessionWithSignature(
		newCtrlConn,
		sessionID,
		keys,
		[]string{"inbound.length=2", "outbound.length=2"},
		"EdDSA_SHA512_Ed25519",
	)

	if err != nil {
		newCtrlConn.Close()
		return nil, err
	}

	p.mu.Lock()
	p.identities[host] = sess
	p.mu.Unlock()
	return sess, nil
}







func main() {
	p := &Proxy{
		identities: make(map[string]*stream.StreamSession),
		keyPool:    make(chan i2pkeys.I2PKeys, 10),
	}
	go p.fillKeyPool()

	proxy := goproxy.NewProxyHttpServer()
	
	
	proxy.OnRequest().DoFunc(func(r *http.Request, ctx *goproxy.ProxyCtx) (*http.Request, *http.Response) {
		host := r.URL.Host
		if !strings.HasSuffix(host, ".i2p") {
			return r, goproxy.NewResponse(r, goproxy.ContentTypeText, http.StatusNotFound, "Not an I2P address")
		}

		// Get Session & Identity from pool
		sess, err := p.GetSession(host)
		if err != nil {
			return r, goproxy.NewResponse(r, goproxy.ContentTypeText, http.StatusInternalServerError, "I2P Session Error")
		}

		//Scrub & Inject Headers 
		r.Header.Del("X-Forwarded-For")
		r.Header.Del("X-Real-IP")
		r.Header.Del("Via")
		r.Header.Del("From")
		r.Header.Del("Proxy-Authorization")
		r.Header.Del("Proxy-Connection")
		
		r.Header.Set("User-Agent", "MYOB/6.66 (AN/ON)")
		r.Header.Set("Connection", "close")
		r.Header.Set("X-Accept-Encoding", "x-i2p-gzip")
		r.Header.Set("X-I2P-DestB32", sess.Keys().Addr().Base32())
		r.Header.Set("X-I2P-DestHash", sess.Keys().Addr().String())
		
		// I2P compression check
		ae := r.Header.Get("Accept-Encoding")
		if ae != "" {
			r.Header.Set("Accept-Encoding", ae+", x-i2p-gzip")
		}

		// Set a custom dialer for this specific request to use the I2P Session
		ctx.RoundTripper = goproxy.RoundTripperFunc(func(req *http.Request, ctx *goproxy.ProxyCtx) (*http.Response, error) {
			transport := &http.Transport{
				DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
					// Forces the library to use SAM stream
					return sess.Dial(host)
				},
				
				DisableKeepAlives: true, 
			}
			return transport.RoundTrip(req)
		})

		return r, nil
	})

	fmt.Println("🚀 GhostPool HTTP I2P Proxy on :9999")
	log.Fatal(http.ListenAndServe(":9999", proxy))
}
