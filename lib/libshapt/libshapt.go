// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026 C. Sayer

// This is a fork of libshapt optimized for bulldozer

package libshapt

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Runsh(appname string, wd string) []string {
	s := bufio.NewScanner(os.Stdin)
	fmt.Printf("\033[1;97m%s in %s> \033[0m", appname, wd)
	if !s.Scan() {
		return nil
	}
	w := strings.Fields(s.Text())
	if len(w) == 0 {
		return Runsh(appname, wd)
	}
	kw1 := w[0]
	kw2 := ""
	if len(w) > 1 {
		kw2 = w[1]
	}
	//pack kw1 and 2 into one slice
	return []string{kw1, kw2}
}
