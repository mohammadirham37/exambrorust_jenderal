package com.jenderalcorp.exambro

import android.content.Context
import android.os.Build

/**
 * Mengenali jendela milik aplikasi lain yang menutupi soal dari tanda pada sentuhan.
 * Panel tepi bawaan sebagian HP selalu menutupi layar, jadi keadaan pada sentuhan
 * pertama dianggap normal. Toast hilang dalam 4 detik sehingga tidak dihitung.
 */
class OverlayDetector {
    private var normal: Boolean? = null
    private var since = 0L

    /** Mengembalikan true sekali untuk setiap jendela yang bertahan. */
    fun onTouch(covered: Boolean, now: Long): Boolean {
        if (normal == null) normal = covered
        if (normal == true) return false
        if (!covered) {
            since = 0
            return false
        }
        if (since == 0L) since = now
        if (since < 0 || now - since < 4000) return false
        since = -1 // sudah dilaporkan
        return true
    }
}

private val EMULATOR_HARDWARE = setOf("goldfish", "ranchu", "vbox86", "ttvm_x86", "nox", "cutf_cvm")

/** Emulator di komputer, misalnya BlueStacks. Chromebook menjalankan Android dengan wajar. */
fun isEmulator(context: Context): Boolean {
    if (context.packageManager.hasSystemFeature("org.chromium.arc")) return false
    return Build.HARDWARE.lowercase() in EMULATOR_HARDWARE ||
        Build.FINGERPRINT.startsWith("generic") ||
        Build.SUPPORTED_ABIS.any { it.startsWith("x86") }
}
