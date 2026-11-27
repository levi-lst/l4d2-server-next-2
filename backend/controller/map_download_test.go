package controller

import (
	"bytes"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"l4d2-manager-next/consts"
	"l4d2-manager-next/logic"
	"l4d2-manager-next/middlewares"

	"github.com/gin-gonic/gin"
)

func TestDownloadMapReturnsInstalledVPKWithOriginalFilename(t *testing.T) {
	_, addons := setupRemoveTestPaths(t)
	name := "测试 地图.vpk"
	contents := []byte{'V', 'P', 'K', 0, 0xff, '\n'}
	if err := os.WriteFile(filepath.Join(addons, name), contents, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(consts.MapListFilePath, []byte(name+"\r\n"), 0644); err != nil {
		t.Fatal(err)
	}
	c, response := newFormTestContext("/maps/download", url.Values{"map": {name}})
	DownloadMap(c)
	if response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), contents) {
		t.Fatalf("status=%d body=%q", response.Code, response.Body.Bytes())
	}
	disposition, params, err := mime.ParseMediaType(response.Header().Get("Content-Disposition"))
	if err != nil || disposition != "attachment" || params["filename"] != name {
		t.Fatalf("Content-Disposition=%q, err=%v", response.Header().Get("Content-Disposition"), err)
	}
	if response.Header().Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("Content-Type=%q", response.Header().Get("Content-Type"))
	}
	if response.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("Cache-Control=%q", response.Header().Get("Cache-Control"))
	}
}

func TestDownloadMapRejectsUnsafeAndUnlistedFiles(t *testing.T) {
	root, addons := setupRemoveTestPaths(t)
	for _, path := range []string{filepath.Join(addons, "unlisted.vpk"), filepath.Join(root, "outside.vpk")} {
		if err := os.WriteFile(path, []byte("secret"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "outside.vpk"), filepath.Join(addons, "linked.vpk")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(addons, "directory.vpk"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(consts.MapListFilePath, []byte("missing.vpk\nlinked.vpk\ndirectory.vpk\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		status int
	}{
		{"", http.StatusBadRequest},
		{"../outside.vpk", http.StatusBadRequest},
		{`..\outside.vpk`, http.StatusBadRequest},
		{"maplist.txt", http.StatusBadRequest},
		{"unlisted.vpk", http.StatusNotFound},
		{"missing.vpk", http.StatusNotFound},
		{"linked.vpk", http.StatusBadRequest},
		{"directory.vpk", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, response := newFormTestContext("/maps/download", url.Values{"map": {tc.name}})
			DownloadMap(c)
			if response.Code != tc.status || strings.Contains(response.Body.String(), "secret") {
				t.Fatalf("status=%d want=%d body=%q", response.Code, tc.status, response.Body.String())
			}
		})
	}
}

func TestDownloadMapRequiresFullPanelAccess(t *testing.T) {
	store := setupAuthControllerStore(t)
	uploader := createMapDownloadCode(t, store)
	guest, err := store.Create(logic.CreateAuthCodeRequest{AccessType: logic.AuthAccessTemporary})
	if err != nil {
		t.Fatal(err)
	}
	_, addons := setupRemoveTestPaths(t)
	if err := os.WriteFile(filepath.Join(addons, "map.vpk"), []byte("map"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(consts.MapListFilePath, []byte("map.vpk\n"), 0644); err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.POST("/maps/download", middlewares.Auth(), DownloadMap)
	for _, tc := range []struct {
		name, credential string
		status           int
	}{
		{"anonymous", "", http.StatusUnauthorized},
		{"upload-only", uploader.Code, http.StatusForbidden},
		{"guest", guest.Code, http.StatusOK},
		{"admin", logic.AdministratorPassword(), http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/maps/download", strings.NewReader("map=map.vpk"))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if tc.credential != "" {
				req.Header.Set("Authorization", "Bearer "+tc.credential)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, req)
			if response.Code != tc.status {
				t.Fatalf("status=%d want=%d body=%q", response.Code, tc.status, response.Body.String())
			}
		})
	}
}
