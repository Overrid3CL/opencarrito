package webhook_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
)

func TestDeliverer_Entregado(t *testing.T) {
	var gotID, gotTS, gotSig, gotUA, gotCT string
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID = r.Header.Get("webhook-id")
		gotTS = r.Header.Get("webhook-timestamp")
		gotSig = r.Header.Get("webhook-signature")
		gotUA = r.Header.Get("User-Agent")
		gotCT = r.Header.Get("Content-Type")
		body, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)

	secret := vectorSecret
	ep := webhook.Endpoint{URL: srv.URL, Secret: secret, Enabled: true}
	d := webhook.NewDeliverer(webhook.DelivererOptions{
		AllowPrivate: true,
		Now:          func() time.Time { return vectorTimestamp },
	})
	status, err := d.Deliver(context.Background(), ep, vectorID, vectorBody)
	if err != nil || status != http.StatusNoContent {
		t.Fatalf("status=%d err=%v", status, err)
	}
	if gotID != vectorID || gotTS != "1796914800" || gotSig != vectorSig {
		t.Fatalf("cabeceras id=%q ts=%q sig=%q", gotID, gotTS, gotSig)
	}
	if gotUA != "Opencarrito-Webhooks/1" || gotCT != "application/json" {
		t.Fatalf("ua=%q ct=%q", gotUA, gotCT)
	}
	if string(body) != string(vectorBody) {
		t.Fatalf("cuerpo %s", body)
	}
}

func TestDeliverer_Redireccion(t *testing.T) {
	var secondHits atomic.Int32
	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		secondHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(second.Close)
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, second.URL, http.StatusFound)
	}))
	t.Cleanup(first.Close)

	d := webhook.NewDeliverer(webhook.DelivererOptions{AllowPrivate: true})
	status, err := d.Deliver(context.Background(), webhook.Endpoint{
		URL: first.URL, Secret: vectorSecret, Enabled: true,
	}, "evt_redirect", []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusFound {
		t.Fatalf("status=%d", status)
	}
	if secondHits.Load() != 0 {
		t.Fatal("el segundo servidor no debió recibir petición")
	}
}

func TestDeliverer_NoResponde(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	d := webhook.NewDeliverer(webhook.DelivererOptions{
		AllowPrivate: true,
		Timeout:      50 * time.Millisecond,
	})
	_, err := d.Deliver(context.Background(), webhook.Endpoint{
		URL: srv.URL, Secret: vectorSecret, Enabled: true,
	}, "evt_timeout", []byte(`{}`))
	if err == nil {
		t.Fatal("esperaba timeout")
	}
	if webhook.RetryableNetMessage(err) != "tiempo agotado" {
		t.Fatalf("mensaje = %q", webhook.RetryableNetMessage(err))
	}
}

func TestDeliverer_NombreQueResuelveALaMaquinaLocal(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	d := webhook.NewDeliverer(webhook.DelivererOptions{AllowPrivate: false})
	_, err := d.Deliver(context.Background(), webhook.Endpoint{
		URL: srv.URL, Secret: vectorSecret, Enabled: true,
	}, "evt_local", []byte(`{}`))
	if err == nil {
		t.Fatal("esperaba rechazo de destino privado")
	}
	if hits.Load() != 0 {
		t.Fatal("no debió llegar ninguna petición")
	}
	if !isDenied(err) {
		t.Fatalf("err = %v", err)
	}
}

func TestDeliverer_ServicioDeMetadatos(t *testing.T) {
	d := webhook.NewDeliverer(webhook.DelivererOptions{AllowPrivate: false, Timeout: 500 * time.Millisecond})
	_, err := d.Deliver(context.Background(), webhook.Endpoint{
		URL: "http://169.254.169.254/latest/meta-data/", Secret: vectorSecret, Enabled: true,
	}, "evt_meta", []byte(`{}`))
	if err == nil {
		t.Fatal("esperaba rechazo del servicio de metadatos")
	}
	if !isDenied(err) {
		t.Fatalf("err = %v, quiero destino no permitido", err)
	}
}

func isDenied(err error) bool {
	return err != nil && (err.Error() == "destino no permitido" ||
		webhook.RetryableNetMessage(err) == "destino no permitido" ||
		err == webhook.ErrDestinationNotAllowed)
}
