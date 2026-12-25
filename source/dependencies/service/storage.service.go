package service

import (
	"crypto/rand"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
)

var savedName = regexp.MustCompile(`^[A-Za-z0-9-]+\.[a-z0-9]+$`)

type Storage struct{ Public, Private Folder }

type Folder struct{ root *os.Root }

func NewStorage(path string) (Storage, error) {
	public, err := openFolder(filepath.Join(path, "public"))
	if err != nil {
		return Storage{}, err
	}
	private, err := openFolder(filepath.Join(path, "private"))
	return Storage{public, private}, err
}

func openFolder(path string) (Folder, error) {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return Folder{}, err
	}
	root, err := os.OpenRoot(path)
	return Folder{root}, err
}

func (f Folder) Save(owner, extension string, data []byte) (name string, err error) {
	name = owner + "-" + rand.Text() + extension
	if !savedName.MatchString(name) {
		return "", fs.ErrInvalid
	}
	if err := f.root.WriteFile(name, data, 0o600); err != nil {
		_ = f.root.Remove(name)
		return "", err
	}
	return name, nil
}

func (f Folder) Read(name string) ([]byte, error) {
	if !savedName.MatchString(name) {
		return nil, fs.ErrNotExist
	}
	return f.root.ReadFile(name)
}

func (f Folder) Delete(name string) error {
	if !savedName.MatchString(name) {
		return fs.ErrNotExist
	}
	return f.root.Remove(name)
}
