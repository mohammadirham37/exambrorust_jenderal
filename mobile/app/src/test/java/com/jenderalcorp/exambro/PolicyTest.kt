package com.jenderalcorp.exambro

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PolicyTest {
    private fun allowed(url: String) = navigationAllowed(url, listOf("sekolah.sch.id", "docs.google.com"))

    @Test
    fun navigation() {
        assertTrue(allowed("https://sekolah.sch.id/ujian?q=a b|c"))
        assertTrue(allowed("https://cbt.sekolah.sch.id/"))
        assertFalse(allowed("https://palsusekolah.sch.id/"))
        assertFalse(allowed("https://sekolah.sch.id.jahat.com/"))
        assertFalse(allowed("https://jahat.com/?x=https://sekolah.sch.id/"))
        assertFalse(allowed("https://sekolah.sch.id@jahat.com/"))
        assertFalse(allowed("intent://sekolah.sch.id/#Intent;scheme=https;end"))
        assertFalse(allowed("javascript:alert(1)"))
    }

    @Test
    fun versions() {
        assertTrue(isNewer("1.10.0", "1.9.9"))
        assertTrue(isNewer("2.0", "1.9.9"))
        assertFalse(isNewer("1.2.0", "1.2.0"))
        assertFalse(isNewer("1.1.9", "1.2.0"))
        assertFalse(isNewer("rusak", "1.2.0"))
    }

    @Test
    fun overlayMustPersist() {
        val toast = OverlayDetector()
        assertFalse(toast.onTouch(false, 1000))
        assertFalse(toast.onTouch(true, 2000))
        assertFalse(toast.onTouch(false, 7000))
        val floating = OverlayDetector()
        assertFalse(floating.onTouch(false, 1000))
        assertFalse(floating.onTouch(true, 2000))
        assertTrue(floating.onTouch(true, 6000))
        assertFalse(floating.onTouch(true, 12000)) // sudah dilaporkan
        val edgePanel = OverlayDetector()
        assertFalse(edgePanel.onTouch(true, 1000))
        assertFalse(edgePanel.onTouch(true, 9000))
    }

    @Test
    fun queueKeepsEventsUntilConfirmed() {
        var now = 0L
        val queue = EventQueue { now }
        assertTrue(queue.add("app_left"))
        now = 1000
        assertFalse(queue.add("app_left")) // digabung karena berdekatan
        now = 5000
        assertTrue(queue.add("app_left"))
        val sent = queue.peek()
        assertEquals(listOf(5000L, 0L), sent.map { it.ageMs })
        queue.add("split_screen") // tiba saat pengiriman berlangsung
        queue.confirm(sent)
        assertEquals(listOf("split_screen"), queue.peek().map { it.type })
    }
}
