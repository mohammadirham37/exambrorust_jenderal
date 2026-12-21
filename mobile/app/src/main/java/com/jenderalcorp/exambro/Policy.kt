package com.jenderalcorp.exambro

import java.net.URI

/**
 * Cocok dengan domain yang diizinkan beserta subdomainnya. Hanya dipakai untuk
 * halaman utama; isi iframe tidak diperiksa.
 */
fun navigationAllowed(url: String, allowedHosts: List<String>): Boolean {
    if (url == "about:blank") return true
    val uri = runCatching { URI(url.substringBefore('?').substringBefore('#')) }.getOrNull() ?: return false
    if (uri.scheme?.lowercase() !in listOf("http", "https")) return false
    val host = uri.host?.lowercase() ?: return false
    return allowedHosts.any { host == it || host.endsWith(".$it") }
}
