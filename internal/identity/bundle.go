package identity

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Bundle is a signed join package for a new member.
type Bundle struct {
	NetworkID      string
	NetworkYAML    []byte
	CACert         []byte
	MemberSeed     []byte
	PolicyPub      string
	RecoveryPub    string
	MeshJSON       []byte
	Manifest       BundleManifest
	ManifestSig    []byte
}

type BundleManifest struct {
	NetworkID   string            `json:"network_id"`
	PolicyPub   string            `json:"policy_pub"`
	RecoveryPub string            `json:"recovery_pub"`
	Files       map[string]string `json:"files"` // path -> sha256 hex
	CreatedAt   string            `json:"created_at"`
	MemberName  string            `json:"member_name"`
}

// CreateBundle builds and signs a join bundle.
func CreateBundle(b *Bundle, policy *PolicyKey, memberName string) ([]byte, error) {
	files := map[string][]byte{
		"network.id":     []byte(b.NetworkID + "\n"),
		"network.yaml":   b.NetworkYAML,
		"ca.crt":         b.CACert,
		"seed.nk":        b.MemberSeed,
		"policy.pub":     []byte(b.PolicyPub + "\n"),
		"recovery.pub":   []byte(b.RecoveryPub + "\n"),
		"mesh.json":      b.MeshJSON,
	}
	manifest := BundleManifest{
		NetworkID:   b.NetworkID,
		PolicyPub:   b.PolicyPub,
		RecoveryPub: b.RecoveryPub,
		Files:       map[string]string{},
		CreatedAt:   time.Now().UTC().Format(time.RFC3339Nano),
		MemberName:  memberName,
	}
	for name, data := range files {
		sum := sha256.Sum256(data)
		manifest.Files[name] = hex.EncodeToString(sum[:])
	}
	manBytes, err := canonicalManifest(manifest)
	if err != nil {
		return nil, err
	}
	sig := policy.Sign(SignPreimage("bundle", b.NetworkID, manBytes))

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	write := func(name string, data []byte, mode int64) error {
		hdr := &tar.Header{Name: "bundle/" + name, Mode: mode, Size: int64(len(data)), ModTime: time.Now()}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		_, err := tw.Write(data)
		return err
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		mode := int64(0o644)
		if n == "seed.nk" {
			mode = 0o400
		}
		if err := write(n, files[n], mode); err != nil {
			return nil, err
		}
	}
	if err := write("manifest.json", manBytes, 0o644); err != nil {
		return nil, err
	}
	if err := write("bundle.sig", sig, 0o644); err != nil {
		return nil, err
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ParseBundle reads and verifies a join bundle against the expected policy public key.
func ParseBundle(data []byte, expectedPolicyPub string) (*Bundle, error) {
	gr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	files := map[string][]byte{}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		name := hdr.Name
		if len(name) > 7 && name[:7] == "bundle/" {
			name = name[7:]
		}
		body, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		files[name] = body
	}

	manBytes, ok := files["manifest.json"]
	if !ok {
		return nil, fmt.Errorf("bundle missing manifest.json")
	}
	sig, ok := files["bundle.sig"]
	if !ok {
		return nil, fmt.Errorf("bundle missing bundle.sig")
	}
	var manifest BundleManifest
	if err := json.Unmarshal(manBytes, &manifest); err != nil {
		return nil, err
	}
	if expectedPolicyPub != "" && manifest.PolicyPub != expectedPolicyPub {
		return nil, fmt.Errorf("bundle policy pub mismatch")
	}
	pub, err := ParsePolicyPublic(manifest.PolicyPub)
	if err != nil {
		return nil, err
	}
	pre := SignPreimage("bundle", manifest.NetworkID, manBytes)
	if !ed25519.Verify(pub, pre, sig) {
		// also try verifying against re-canonicalized manifest
		can, err := canonicalManifest(manifest)
		if err != nil {
			return nil, fmt.Errorf("invalid bundle signature")
		}
		if !ed25519.Verify(pub, SignPreimage("bundle", manifest.NetworkID, can), sig) {
			return nil, fmt.Errorf("invalid bundle signature")
		}
	}
	for name, want := range manifest.Files {
		got, ok := files[name]
		if !ok {
			return nil, fmt.Errorf("bundle missing %s", name)
		}
		sum := sha256.Sum256(got)
		if hex.EncodeToString(sum[:]) != want {
			return nil, fmt.Errorf("bundle file digest mismatch: %s", name)
		}
	}
	return &Bundle{
		NetworkID:   manifest.NetworkID,
		NetworkYAML: files["network.yaml"],
		CACert:      files["ca.crt"],
		MemberSeed:  files["seed.nk"],
		PolicyPub:   manifest.PolicyPub,
		RecoveryPub: manifest.RecoveryPub,
		MeshJSON:    files["mesh.json"],
		Manifest:    manifest,
		ManifestSig: sig,
	}, nil
}

// WriteBundleFile writes raw bundle bytes to path.
func WriteBundleFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func canonicalManifest(m BundleManifest) ([]byte, error) {
	// stable JSON with sorted file keys
	type out struct {
		NetworkID   string            `json:"network_id"`
		PolicyPub   string            `json:"policy_pub"`
		RecoveryPub string            `json:"recovery_pub"`
		Files       map[string]string `json:"files"`
		CreatedAt   string            `json:"created_at"`
		MemberName  string            `json:"member_name"`
	}
	return json.Marshal(out(m))
}
