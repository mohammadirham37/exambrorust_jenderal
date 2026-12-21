package com.jenderalcorp.exambro

import java.util.UUID

/**
 * Antrean aktivitas yang belum dikonfirmasi server. Umur kejadian dihitung dari
 * jam monotonik [now] karena jam HP siswa sering salah.
 */
class EventQueue(private val now: () -> Long) {
    private class Item(val id: String, val type: String, val detail: String, val at: Long)

    private val items = ArrayDeque<Item>()
    private val lastSeen = mutableMapOf<Pair<String, String>, Long>()

    val isEmpty get() = synchronized(this) { items.isEmpty() }

    /** Mengembalikan false bila kejadian identik baru saja dicatat. */
    @Synchronized
    fun add(type: String, detail: String = ""): Boolean {
        val t = now()
        val last = lastSeen.put(type to detail, t)
        if (last != null && t - last < DEDUPE_MS || items.size >= LIMIT) return false
        items.addLast(Item(UUID.randomUUID().toString(), type, detail, t))
        return true
    }

    @Synchronized
    fun peek(): List<EventBody> = items.take(BATCH).map { EventBody(it.id, it.type, it.detail, now() - it.at) }

    /** Dipanggil setelah server mengonfirmasi hasil [peek]. */
    @Synchronized
    fun confirm(sent: List<EventBody>) {
        val ids = sent.mapTo(HashSet()) { it.id }
        items.removeAll { it.id in ids }
    }

    private companion object {
        const val DEDUPE_MS = 3000L
        const val LIMIT = 2000
        const val BATCH = 100
    }
}
