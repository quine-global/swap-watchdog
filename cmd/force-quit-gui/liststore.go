package main

// setRow fills one row of the process list in a single gtk_list_store_set
// call, instead of gotk3's ListStore.Set. In gotk3 0.6.3, Set turns each
// value into a GValue whose C struct is never freed (glib.ValueInit's
// finalizer unsets the value but doesn't g_free it): 8 values a row, every
// row, every 2 s refresh, and after a day the window held over 3 GB, all of
// it in swap (2026-12-08). gtk_list_store_set copies what it's given; the
// strings are freed here.

// #cgo pkg-config: gtk+-3.0
// #include <stdlib.h>
// #include <gtk/gtk.h>
//
// static void fq_set_row(void *store, void *iter,
//                        gint c_pid, gint pid, gint c_name, const gchar *name,
//                        gint c_rss, const gchar *rss, gint c_swap, const gchar *swap,
//                        gint c_total, const gchar *total,
//                        gint c_rss_kb, gint64 rss_kb, gint c_swap_kb, gint64 swap_kb,
//                        gint c_total_kb, gint64 total_kb)
// {
//   gtk_list_store_set (GTK_LIST_STORE (store), (GtkTreeIter *) iter,
//                       c_pid, pid, c_name, name, c_rss, rss, c_swap, swap,
//                       c_total, total, c_rss_kb, rss_kb, c_swap_kb, swap_kb,
//                       c_total_kb, total_kb, -1);
// }
import "C"

import (
	"fmt"
	"unsafe"

	"github.com/gotk3/gotk3/gtk"
)

func setRow(store *gtk.ListStore, iter *gtk.TreeIter, p procInfo) {
	cstr := func(s string) *C.gchar { return (*C.gchar)(C.CString(s)) }
	name := cstr(p.name)
	rss := cstr(fmt.Sprintf("%.1f", float64(p.rssKB)/1024))
	swap := cstr(fmt.Sprintf("%.1f", float64(p.swapKB)/1024))
	total := cstr(fmt.Sprintf("%.1f", float64(p.totalKB)/1024))
	defer func() {
		for _, s := range []*C.gchar{name, rss, swap, total} {
			C.free(unsafe.Pointer(s))
		}
	}()
	C.fq_set_row(unsafe.Pointer(store.Native()), unsafe.Pointer(&iter.GtkTreeIter),
		C.gint(colPID), C.gint(p.pid), C.gint(colName), name,
		C.gint(colRSS), rss, C.gint(colSwap), swap, C.gint(colTotal), total,
		C.gint(colRSSKB), C.gint64(p.rssKB), C.gint(colSwapKB), C.gint64(p.swapKB),
		C.gint(colTotalKB), C.gint64(p.totalKB))
}
