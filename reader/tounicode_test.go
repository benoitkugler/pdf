package reader

import (
	"testing"

	"github.com/benoitkugler/pdf/fonts/cmaps"
	"github.com/benoitkugler/pdf/model"
	"github.com/benoitkugler/pdf/reader/file"
	"github.com/benoitkugler/pdf/reader/streams"
)

const toUnicodeCMap = `/CIDInit /ProcSet findresource begin
12 dict begin
begincmap
/CIDSystemInfo
<< /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def
/CMapName /Adobe-Identity-UCS def
/CMapType 2 def
1 begincodespacerange
<0000> <ffff>
endcodespacerange
1 beginbfchar
<0003> <0041>
endbfchar
endcmap
CMapName currentdict /CMap defineresource pop
end
end
`

func newToUnicodeStream(args model.ObjDict) model.ObjStream {
	if args == nil {
		args = model.ObjDict{"Type": model.ObjName("CMap")}
	}
	return model.ObjStream{Args: args, Content: []byte(toUnicodeCMap)}
}

// TestResolveToUnicodeWithoutUseCMap checks that a self-contained ToUnicode
// CMap is not discarded just because it does not declare a UseCMap entry.
func TestResolveToUnicodeWithoutUseCMap(t *testing.T) {
	var r resolver
	u, err := r.resolveToUnicode(newToUnicodeStream(nil))
	if err != nil {
		t.Fatal(err)
	}
	if u == nil {
		t.Fatal("expected a ToUnicode CMap, got nil")
	}
	if u.UseCMap != nil {
		t.Fatalf("unexpected UseCMap: %T", u.UseCMap)
	}

	content, err := streams.DecodeStream(u.Stream)
	if err != nil {
		t.Fatal(err)
	}
	cmap, err := cmaps.ParseUnicodeCMap(content)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(cmap.ProperLookupTable()[model.CID(3)]); got != "A" {
		t.Fatalf("expected code 3 to map to A, got %q", got)
	}
}

func TestResolveToUnicodeUseCMap(t *testing.T) {
	const predefined = model.UnicodeCMapBasePredefined("Adobe-Japan1-UCS2")

	t.Run("predefined", func(t *testing.T) {
		var r resolver
		u, err := r.resolveToUnicode(newToUnicodeStream(model.ObjDict{
			"Type":    model.ObjName("CMap"),
			"UseCMap": model.ObjName(predefined),
		}))
		if err != nil {
			t.Fatal(err)
		}
		if u == nil || u.UseCMap != predefined {
			t.Fatalf("expected predefined UseCMap, got %#v", u)
		}
	})

	t.Run("self reference", func(t *testing.T) {
		ref := model.ObjIndirectRef{ObjectNumber: 42}
		r := resolver{file: file.PDFFile{XrefTable: file.XrefTable{
			ref.ObjectNumber: newToUnicodeStream(model.ObjDict{
				"Type":    model.ObjName("CMap"),
				"UseCMap": ref,
			}),
		}}}
		u, err := r.resolveToUnicode(ref)
		if err != nil {
			t.Fatal(err)
		}
		if u == nil || u.UseCMap != nil {
			t.Fatalf("expected CMap without inherited CMap, got %#v", u)
		}
	})
}
