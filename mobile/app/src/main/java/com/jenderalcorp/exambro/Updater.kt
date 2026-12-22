package com.jenderalcorp.exambro

import java.io.File
import java.io.IOException
import java.util.concurrent.TimeUnit
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import okhttp3.OkHttpClient
import okhttp3.Request

private const val RELEASES = "https://github.com/mohammadirham37/exambrorust_jenderal/releases"

/** Benar bila [candidate] lebih baru dari [current]; keduanya berbentuk 1.2.3. */
fun isNewer(candidate: String, current: String): Boolean {
    val (a, b) = listOf(candidate, current).map { v -> v.split('.').map { it.toIntOrNull() ?: return false } }
    for (i in 0 until maxOf(a.size, b.size)) {
        val order = a.getOrElse(i) { 0 }.compareTo(b.getOrElse(i) { 0 })
        if (order != 0) return order > 0
    }
    return false
}

/** Pembaruan dari rilis GitHub. Android menolak APK yang tidak ditandatangani dengan kunci yang sama. */
class Updater(private val directory: File) {
    private val http = OkHttpClient.Builder().connectTimeout(10, TimeUnit.SECONDS).build()
    private val json = Json { ignoreUnknownKeys = true }

    @Serializable
    private data class Latest(val version: String)

    /** Versi baru bila ada. Gagal memeriksa diabaikan; siswa tetap bisa ujian. */
    suspend fun check(): String? = withContext(Dispatchers.IO) {
        runCatching {
            get("$RELEASES/latest/download/latest.json").use { json.decodeFromString<Latest>(it.body.string()).version }
        }.getOrNull()?.takeIf { isNewer(it, BuildConfig.VERSION_NAME) }
    }

    @Throws(IOException::class)
    suspend fun download(version: String, onProgress: (Int) -> Unit): File = withContext(Dispatchers.IO) {
        directory.deleteRecursively()
        directory.mkdirs()
        val file = File(directory, "ExamBro-$version.apk")
        get("$RELEASES/download/v$version/ExamBro-Android.apk").use { res ->
            val total = res.body.contentLength()
            res.body.byteStream().use { input ->
                file.outputStream().use { output ->
                    val buffer = ByteArray(64 * 1024)
                    var done = 0L
                    while (true) {
                        val n = input.read(buffer)
                        if (n < 0) break
                        output.write(buffer, 0, n)
                        done += n
                        if (total > 0) onProgress((done * 100 / total).toInt())
                    }
                }
            }
        }
        file
    }

    private fun get(url: String) = http.newCall(Request.Builder().url(url).build()).execute().also {
        if (!it.isSuccessful) {
            it.close()
            throw IOException("HTTP ${it.code}")
        }
    }
}
