export function microphoneError(error: unknown) {
    if (error instanceof DOMException) {
        if (error.name === 'NotAllowedError' || error.name === 'SecurityError')
            return 'Akses mikrofon ditolak. Izinkan mikrofon di pengaturan situs lalu coba lagi.';
        if (error.name === 'NotFoundError') return 'Mikrofon tidak ditemukan. Sambungkan perangkat lalu coba lagi.';
        if (error.name === 'NotReadableError')
            return 'Mikrofon tidak dapat digunakan. Periksa perangkat atau aplikasi lain.';
    }
    return 'Mikrofon tidak dapat diaktifkan. Periksa izin dan perangkat lalu coba lagi.';
}
