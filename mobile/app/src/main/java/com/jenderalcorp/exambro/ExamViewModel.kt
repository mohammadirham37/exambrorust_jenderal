package com.jenderalcorp.exambro

import android.app.Application
import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.os.Build
import android.os.SystemClock
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.core.content.FileProvider
import androidx.core.content.edit
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import java.io.File
import java.io.IOException
import java.util.UUID
import kotlinx.coroutines.Job
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull
import okhttp3.HttpUrl.Companion.toHttpUrl

data class ExamState(
    val session: Session,
    val roomName: String = session.roomName,
    val violations: Int = session.violationCount,
    val online: Boolean = true,
    /** Layar sedang disematkan dan tidak dibagi; soal hanya tampil bila true. */
    val locked: Boolean = false,
    /** Ada jendela lain di layar; siswa harus menutupnya dulu. */
    val shared: Boolean = false,
    val finishing: Boolean = false,
)

class ExamViewModel(app: Application) : AndroidViewModel(app) {
    private val prefs = app.getSharedPreferences("exambro", Context.MODE_PRIVATE)
    private val deviceId = prefs.getString("device_id", null)
        ?: UUID.randomUUID().toString().also { id -> prefs.edit { putString("device_id", id) } }

    val savedEmail get() = prefs.getString("email", null).orEmpty()

    var exam by mutableStateOf<ExamState?>(null)
        private set
    var message by mutableStateOf<String?>(null)
        private set
    var isError by mutableStateOf(false)
        private set
    var loggingIn by mutableStateOf(false)
        private set

    /** Versi baru yang bisa dipasang. */
    var update by mutableStateOf<String?>(null)
        private set
    /** Persen unduhan pembaruan; null bila tidak sedang mengunduh. */
    var updateProgress by mutableStateOf<Int?>(null)
        private set

    private val updater = Updater(File(app.cacheDir, "update"))

    private var api: Api? = null
    private var queue = newQueue()
    private var syncJob: Job? = null
    private val wake = Channel<Unit>(Channel.CONFLATED)

    init {
        checkUpdate()
    }

    private fun checkUpdate() {
        viewModelScope.launch { update = updater.check() }
    }

    /** Mengunduh versi baru lalu membuka pemasang bawaan Android. */
    fun installUpdate() {
        val version = update ?: return
        if (updateProgress != null || loggingIn || exam != null) return
        updateProgress = 0
        message = null
        viewModelScope.launch {
            try {
                val file = updater.download(version) { updateProgress = it }
                val context = getApplication<Application>()
                val uri = FileProvider.getUriForFile(context, "${context.packageName}.update", file)
                context.startActivity(
                    Intent(Intent.ACTION_VIEW)
                        .setDataAndType(uri, "application/vnd.android.package-archive")
                        .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK),
                )
            } catch (_: IOException) {
                showMessage("Pembaruan gagal diunduh. Periksa koneksi internet, lalu coba lagi.", error = true)
            } catch (_: ActivityNotFoundException) {
                showMessage("Pemasang tidak tersedia. Unduh versi terbaru dari exambro.jenderalcorp.com.", error = true)
            } finally {
                updateProgress = null
            }
        }
    }

    private fun newQueue() = EventQueue { SystemClock.elapsedRealtime() }

    fun login(email: String, token: String, name: String) {
        if (loggingIn || updateProgress != null || exam != null) return
        prefs.edit { putString("email", email.trim()) }
        loggingIn = true
        message = null
        viewModelScope.launch {
            try {
                val client = Api(BuildConfig.SERVER.toHttpUrl())
                val session = client.login(
                    LoginRequest(
                        proctorEmail = email, token = token, name = name, deviceId = deviceId,
                        deviceName = "${Build.MANUFACTURER} ${Build.MODEL}", appVersion = BuildConfig.VERSION_NAME,
                        platform = "android",
                    ),
                )
                api = client
                queue = newQueue()
                exam = ExamState(session)
                syncJob = viewModelScope.launch { syncLoop(session) }
            } catch (e: ApiException) {
                showMessage(e.message.orEmpty(), error = true)
            } finally {
                loggingIn = false
            }
        }
    }

    fun report(type: String, detail: String = "") {
        if (exam != null && queue.add(type, detail)) wake.trySend(Unit)
    }

    fun setLocked(locked: Boolean, shared: Boolean) {
        val current = exam ?: return
        if (current.locked != locked || current.shared != shared) {
            exam = current.copy(locked = locked, shared = shared)
            wake.trySend(Unit)
        }
    }

    /** Siswa tetap boleh keluar saat offline; dashboard menampilkannya sebagai Offline. */
    fun finish() {
        val current = exam ?: return
        if (current.finishing) return
        exam = current.copy(finishing = true)
        syncJob?.cancel()
        viewModelScope.launch {
            val sent = runCatching { send(current.session, finish = true) }.isSuccess
            end(
                if (sent) "Ujian selesai. Perangkat sudah tidak terkunci."
                else "Ujian selesai, tetapi server tidak terhubung. Beri tahu proktor bahwa Anda sudah selesai.",
            )
        }
    }

    private suspend fun syncLoop(session: Session) {
        while (true) {
            try {
                if (send(session, finish = false)) return end("Ujian telah diakhiri oleh proktor.")
                if (queue.isEmpty) {
                    val interval = session.syncIntervalSeconds.coerceIn(5, 120) * 1000
                    withTimeoutOrNull(interval) { wake.receive() }
                }
            } catch (e: ApiException) {
                if (e.code == "session_invalid") {
                    return end("Sesi ini tidak berlaku lagi. Minta token baru ke proktor untuk masuk kembali.")
                }
                exam = exam?.copy(online = false)
                delay(5000)
            }
        }
    }

    /** Mengembalikan true bila server menyatakan ujian sudah berakhir. */
    private suspend fun send(session: Session, finish: Boolean): Boolean {
        val events = queue.peek()
        val res = api!!.sync(session.token, SyncRequest(exam?.locked == true, events), finish)
        queue.confirm(events)
        exam = exam?.copy(online = true, roomName = res.roomName, violations = res.violationCount)
        return res.finished
    }

    private fun end(text: String) {
        exam = null
        showMessage(text, error = false)
        checkUpdate()
    }

    private fun showMessage(text: String, error: Boolean) {
        message = text
        isError = error
    }
}
