// Generated Code Do Not Modify
// jpackage org.allbinary.device

// jclass OpenGLESGraphics extends Graphics implements OpenGLSurfaceChangedInterface GraphicsInterface
// jfield OpenGLESGraphics commonStrings gl
var OpenGLESGraphics__sinit int64 = 0
func OpenGLESGraphics__clinit() int64 {
    if (OpenGLESGraphics__sinit != 0) {
        return 0
    }
    OpenGLESGraphics__sinit = 1
    Graphics__clinit()
    return 0
    return 0
}
func OpenGLESGraphics__initFields(this int64) int64 {
    OpenGLESGraphics__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    OpenGLESGraphics__uset_gl(this, NullGL10__sget_NULL_GL10())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OpenGLESGraphics__init_0(this int64) int64 {
    Graphics__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OpenGLESGraphics__initFields(this)
    return 0
    return 0
}
func OpenGLESGraphics__new_0() int64 {
    OpenGLESGraphics__clinit()
    var this int64 = jnew(jcid_OpenGLESGraphics, jsize_OpenGLESGraphics)
    _ = this
    OpenGLESGraphics__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLESGraphics__m_updateGL_1__pO(this int64, p_gl int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    return 0
    return 0
}
func OpenGLESGraphics__m_set_1__pO(this int64, p_gl int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    return 0
    return 0
}
func OpenGLESGraphics__m_init_0(this int64) int64 {
    return 0
    return 0
}
func OpenGLESGraphics__m_update_0(this int64) int64 {
    return 0
    return 0
}
func OpenGLESGraphics__m_setOrthoginalMode_0(this int64) int64 {
    return 0
    return 0
}
func OpenGLESGraphics__m_setCameraMode_0(this int64) int64 {
    return 0
    return 0
}
func OpenGLESGraphics__m_getGl10_0(this int64) int64 {
        return OpenGLESGraphics__uget_gl(this)
    return 0
    return 0
}
func OpenGLESGraphics__m_setFontDebug_2__pOO(this int64, p_font int64, p_fontDebug int64) int64 {
    var l_font int64 = p_font
    _ = l_font
    var l_fontDebug int64 = p_fontDebug
    _ = l_fontDebug
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

