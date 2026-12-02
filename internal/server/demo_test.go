package server

import (
	"image"
	_ "image/jpeg"
	"testing"
)

// Every photo a sample dish names is bundled and is a readable image.
func TestDemoPhotosBundled(t *testing.T) {
	for _, s := range []demoShop{demoKitchen, demoCafe, demoFastFood} {
		for _, c := range s.cats {
			for _, m := range c.items {
				if m.photo == "" {
					continue
				}
				f, err := demoPhotoFiles.Open("demophotos/" + m.photo + ".jpg")
				if err != nil {
					t.Errorf("%s: %v", m.en, err)
					continue
				}
				if _, _, err := image.Decode(f); err != nil {
					t.Errorf("%s: %v", m.en, err)
				}
				f.Close()
			}
		}
	}
}
