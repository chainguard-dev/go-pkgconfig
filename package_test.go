// Copyright 2023 Chainguard, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package pkgconfig

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_LoadPackage(t *testing.T) {
	pkg, err := Load("testdata/libpng.pc")
	require.NoError(t, err)

	require.Equal(t, pkg.Name, "libpng")
	require.Equal(t, pkg.Version, "1.6.40")
	require.Equal(t, pkg.Description, "Loads and saves PNG files")

	require.Equal(t, pkg.RequiresPrivate[0].Identifier, "zlib")
}

func Test_WhitespaceTolerance(t *testing.T) {
	pkg, err := Load("testdata/libpng-whitespace.pc")
	require.NoError(t, err)

	require.Equal(t, pkg.Name, "libpng")
	require.Equal(t, pkg.Version, "1.6.40")
	require.Equal(t, pkg.Description, "Loads and saves PNG files")

	require.Equal(t, pkg.RequiresPrivate[0].Identifier, "zlib")
}

func Test_CommentParsing(t *testing.T) {
	pkg, err := Load("testdata/lzo2.pc")

	require.NoError(t, err)

	require.Equal(t, pkg.Name, "lzo2")
	require.Equal(t, pkg.Version, "2.10")
	require.Equal(t, pkg.URL, "http://www.oberhumer.com/opensource/lzo/")
}

func Test_LoadOpenBLAS(t *testing.T) {
	pkg, err := Load("testdata/openblas.pc")
	require.NoError(t, err)

	require.Equal(t, pkg.Name, "openblas")
	require.Equal(t, pkg.Description, "OpenBLAS is an optimized BLAS library based on GotoBLAS2 1.13 BSD version")
	require.Equal(t, pkg.Version, "0.3.23")
}

func Test_LoadPython(t *testing.T) {
	pkg, err := Load("testdata/python-3.11.pc")
	require.NoError(t, err)

	require.Equal(t, pkg.Name, "Python")
	require.Equal(t, pkg.Version, "3.11")
}

func Test_LoadPlusInModuleName(t *testing.T) {
	pkg, err := Load("testdata/cairomm-1.0.pc")
	require.NoError(t, err)

	require.Equal(t, "cairomm", pkg.Name)
	require.Equal(t, "1.14.5", pkg.Version)

	require.Len(t, pkg.Requires, 2)
	require.Equal(t, "sigc++-2.0", pkg.Requires[0].Identifier)
	require.Equal(t, "2.6.0", pkg.Requires[0].Version)
	require.Equal(t, "cairo", pkg.Requires[1].Identifier)
	require.Equal(t, "1.12.0", pkg.Requires[1].Version)
}

func Test_ParsePlusInModuleName(t *testing.T) {
	pkg, err := Parse("Name: gtkmm\nVersion: 3.24.9\nRequires: gtk+-3.0, libxml++-2.6\nRequires.private: gtk+-wayland-3.0\n")
	require.NoError(t, err)

	require.Equal(t, []Dependency{{Identifier: "gtk+-3.0"}, {Identifier: "libxml++-2.6"}}, pkg.Requires)
	require.Equal(t, []Dependency{{Identifier: "gtk+-wayland-3.0"}}, pkg.RequiresPrivate)
}
