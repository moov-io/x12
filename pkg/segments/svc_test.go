// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package segments

import (
	"testing"

	"github.com/moov-io/x12/pkg/util"
	"github.com/stretchr/testify/require"
)

func TestForSVC(t *testing.T) {
	t.Run("parsing of svc segment", func(t *testing.T) {
		seg := NewSVC(nil)

		in := "SVC*1-1180*174****11:B:1*~"
		read, err := seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "unable to parse svc's element (03), the element is required", err.Error())
		require.Equal(t, 0, read)

		in = "SVC*1-1180*174****11:B:1*Y*A*Y*Y*P*********~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "unable to parse svc's element (03), the element is required", err.Error())
		require.Equal(t, 0, read)

		in = "SVC*1-1180*174****11:B:1*~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "unable to parse svc's element (03), the element is required", err.Error())
		require.Equal(t, 0, read)

		in = "DMT~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "svc segment contains invalid code", err.Error())
		require.Equal(t, 0, read)

	})

	t.Run("encoding of SVC segment", func(t *testing.T) {
		seg := NewSVC(nil)

		require.Equal(t, "SVC***~", seg.String())

		in := "SVC*11<B<1*100*80****11<B<1~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		read, err = seg.Parse(in, util.SegmentTerminator, "<")
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		err = seg.Validate(nil)
		require.NoError(t, err)
	})

	t.Run("svc segment with a full submitted procedure", func(t *testing.T) {
		// SVC06 is a procedure composite like SVC01: qualifier, code, four modifiers and a description
		for _, in := range []string{
			"SVC*HC:99213*100*80**1*HC:99215:25:59:76:77:XE~",
			"SVC*HC:99213*100*80**1*HC:99215:25:59:76:77:OFFICE VISIT~",
			"SVC*NU:0450*100*80**1*NU:0451:A:B:C:D~",
			"SVC*HC:99213:25*100*80*0510*1*HC:99215~",
			"SVC*HC:99213*100*80**1~",
		} {
			seg := NewSVC(nil)
			read, err := seg.Parse(in)
			require.NoError(t, err)
			require.Equal(t, len(in), read)
			require.Equal(t, in, seg.String())
			require.NoError(t, seg.Validate(nil))
		}

		seg := NewSVC(nil)
		_, err := seg.Parse("SVC*HC:99213*100*80**1*HC:99215:25:59:76:77:XE~")
		require.NoError(t, err)

		submitted, ok := seg.GetFieldByIndex("06").(*ServiceProcedure)
		require.True(t, ok)
		require.Equal(t, "HC", submitted.ProductIdQualifier)
		require.Equal(t, "99215", submitted.ProductId1)
		require.Equal(t, "25", submitted.ProcedureModifier1)
		require.Equal(t, "59", submitted.ProcedureModifier2)
		require.Equal(t, "76", submitted.ProcedureModifier3)
		require.Equal(t, "77", submitted.ProcedureModifier4)
		require.Equal(t, "XE", submitted.Description)
	})

}
