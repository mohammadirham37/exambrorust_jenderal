package com.jenderalcorp.exambro

import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

@Composable
fun ExamBroTheme(content: @Composable () -> Unit) {
    val colors = darkColorScheme(
        primary = Color(0xFF22D3EE), onPrimary = Color(0xFF06222A),
        background = Color(0xFF0A0E17), surface = Color(0xFF0A0E17),
        surfaceContainerHigh = Color(0xFF111827), error = Color(0xFFFB7185),
    )
    MaterialTheme(colorScheme = colors) { Surface(Modifier.fillMaxSize(), content = content) }
}

@Composable
fun LoginScreen(vm: ExamViewModel, onLogin: (email: String, token: String, name: String) -> Unit) {
    var email by remember { mutableStateOf(vm.savedEmail) }
    var token by remember { mutableStateOf("") }
    var name by remember { mutableStateOf("") }

    Box(Modifier.fillMaxSize().safeDrawingPadding().verticalScroll(rememberScrollState()), Alignment.TopCenter) {
        Column(
            Modifier.widthIn(max = 440.dp).fillMaxWidth().padding(24.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Image(painterResource(R.drawable.logo), contentDescription = null, Modifier.size(48.dp))
                Column {
                    Text("ExamBro Jenderal", style = MaterialTheme.typography.titleLarge, fontWeight = FontWeight.SemiBold)
                    Text("Masuk ujian", color = MaterialTheme.colorScheme.onSurfaceVariant)
                }
            }
            vm.message?.let {
                Text(it, color = if (vm.isError) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.primary)
            }
            vm.update?.let { version ->
                Row(
                    Modifier.fillMaxWidth().background(MaterialTheme.colorScheme.surfaceContainerHigh, MaterialTheme.shapes.medium)
                        .padding(start = 16.dp, end = 8.dp, top = 8.dp, bottom = 8.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    val progress = vm.updateProgress
                    Text(
                        if (progress == null) "Versi $version tersedia" else "Mengunduh pembaruan $progress%",
                        Modifier.weight(1f),
                    )
                    TextButton(vm::installUpdate, enabled = progress == null && !vm.loggingIn) { Text("Perbarui") }
                }
            }
            OutlinedTextField(
                email, { email = it }, Modifier.fillMaxWidth(), singleLine = true,
                label = { Text("Email proktor") }, placeholder = { Text("guru@sekolah.sch.id") },
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email),
            )
            OutlinedTextField(
                token, { token = it.uppercase().filter(Char::isLetterOrDigit).take(6) }, Modifier.fillMaxWidth(),
                singleLine = true, label = { Text("Token ujian") },
                textStyle = MaterialTheme.typography.titleLarge.copy(fontFamily = FontFamily.Monospace, letterSpacing = 4.sp),
                keyboardOptions = KeyboardOptions(KeyboardCapitalization.Characters, autoCorrectEnabled = false),
            )
            OutlinedTextField(
                name, { name = it.take(100) }, Modifier.fillMaxWidth(), singleLine = true,
                label = { Text("Nama peserta") },
                keyboardOptions = KeyboardOptions(KeyboardCapitalization.Words),
            )
            Text(
                "HP akan terkunci selama ujian. Saat muncul pertanyaan, pilih \"Sematkan\" atau \"Pin\".",
                style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Button(
                { onLogin(email, token, name) }, Modifier.fillMaxWidth().height(52.dp),
                enabled = !vm.loggingIn && vm.updateProgress == null && email.isNotBlank() && token.length == 6 && name.isNotBlank(),
            ) { Text(if (vm.loggingIn) "Memeriksa token..." else "Mulai ujian") }
        }
    }
}

@Composable
fun ExamScreen(exam: ExamState, onPin: () -> Unit, onFinish: () -> Unit, onBlocked: (String) -> Unit) {
    var confirm by remember { mutableStateOf(false) }
    var reload by remember { mutableIntStateOf(0) }
    // Halaman dibuat setelah penguncian pertama, lalu dipertahankan agar jawaban tidak hilang.
    var opened by remember { mutableStateOf(false) }
    if (exam.locked) opened = true

    Column(Modifier.fillMaxSize().safeDrawingPadding()) {
        Row(
            Modifier.fillMaxWidth().background(MaterialTheme.colorScheme.surfaceContainerHigh).padding(start = 12.dp, end = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(Modifier.weight(1f).padding(vertical = 6.dp)) {
                Text(exam.session.participantName, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                val problems = listOfNotNull(
                    "Koneksi terputus".takeIf { !exam.online },
                    "${exam.violations} pelanggaran".takeIf { exam.violations > 0 },
                )
                Text(
                    problems.joinToString(" · ").ifEmpty { exam.roomName }, maxLines = 1, overflow = TextOverflow.Ellipsis,
                    style = MaterialTheme.typography.bodySmall,
                    color = if (problems.isEmpty()) MaterialTheme.colorScheme.onSurfaceVariant else MaterialTheme.colorScheme.error,
                )
            }
            TextButton({ reload++ }) { Text("Muat ulang") }
            TextButton({ confirm = true }) { Text("Selesai") }
        }
        Box(Modifier.weight(1f).fillMaxWidth()) {
            if (opened) {
                ExamWebView(exam.session, reload, visible = exam.locked, onBlocked)
                Watermark("${exam.roomName} · ${exam.session.participantName}")
            }
            if (!exam.locked) NotLocked(exam.shared, onPin)
        }
    }

    if (confirm) AlertDialog(
        onDismissRequest = { confirm = false },
        title = { Text("Selesai ujian?") },
        text = { Text("Pastikan jawaban sudah dikirim. Halaman ujian akan ditutup dan kunci layar dilepas.") },
        confirmButton = {
            TextButton(onFinish, enabled = !exam.finishing) { Text(if (exam.finishing) "Mengirim..." else "Ya, selesai") }
        },
        dismissButton = { TextButton({ confirm = false }) { Text("Batal") } },
    )
}

@Composable
private fun NotLocked(shared: Boolean, onPin: () -> Unit) {
    Column(
        Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).padding(32.dp),
        verticalArrangement = Arrangement.Center, horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Text(if (shared) "Tutup jendela lain" else "Layar belum terkunci", style = MaterialTheme.typography.headlineSmall)
        Spacer(Modifier.height(8.dp))
        Text(
            if (shared) {
                "Soal disembunyikan karena ada jendela melayang atau layar terpisah. Tutup jendela itu, lalu ketuk layar ini."
            } else {
                "Soal tampil setelah aplikasi disematkan. Pilih \"Sematkan\" atau \"Pin\" saat diminta."
            },
            textAlign = TextAlign.Center, color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Spacer(Modifier.height(24.dp))
        Button(onPin) { Text("Kunci layar dan lanjutkan") }
    }
}

@Composable
private fun Watermark(text: String) {
    Column(Modifier.fillMaxSize().alpha(0.10f).clearAndSetSemantics {}, Arrangement.SpaceEvenly, Alignment.CenterHorizontally) {
        repeat(5) { Text(text, Modifier.rotate(-24f), color = Color.Gray, fontWeight = FontWeight.SemiBold, maxLines = 1) }
    }
}
