// Generated Code Do Not Modify
// jpackage org.platform.opengl

// jclass OpenGLGLUUtils extends Object
var OpenGLGLUUtils__sinit int64 = 0
var OpenGLGLUUtils__sv_instance int64 = 0
func OpenGLGLUUtils__sget_instance() int64 {
    OpenGLGLUUtils__clinit()
    return OpenGLGLUUtils__sv_instance
    return 0
}
func OpenGLGLUUtils__sset_instance(v int64) int64 {
    OpenGLGLUUtils__clinit()
    OpenGLGLUUtils__sv_instance = v
    return v
    return 0
}
func OpenGLGLUUtils__clinit() int64 {
    if (OpenGLGLUUtils__sinit != 0) {
        return 0
    }
    OpenGLGLUUtils__sinit = 1
    Object__clinit()
    OpenGLGLUUtils__sv_instance = OpenGLGLUUtils__new_0()
    return 0
    return 0
}
func OpenGLGLUUtils__initFields(this int64) int64 {
    return 0
    return 0
}
func OpenGLGLUUtils__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return OpenGLGLUUtils__initFields(this)
    return 0
}
func OpenGLGLUUtils__new_0() int64 {
    OpenGLGLUUtils__clinit()
    var this int64 = jnew(jcid_OpenGLGLUUtils, jsize_OpenGLGLUUtils)
    _ = this
    OpenGLGLUUtils__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLGLUUtils__s_getInstance_0() int64 {
    OpenGLGLUUtils__clinit()
        return OpenGLGLUUtils__sget_instance()
    return 0
    return 0
}
func OpenGLGLUUtils__m_makeByteBuffer_2__pOZ(this int64, p_bmp int64, p_flip int64) int64 {
    var l_bmp int64 = p_bmp
    _ = l_bmp
    var l_flip int64 = p_flip
    _ = l_flip
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OpenGLGLUUtils__m_texImage2D_8__pOSIIZOIZ__xGL10_String_int_int_boolean_OpenGLESImage_int_boolean(this int64, p_gl int64, p_glVersion int64, p_target int64, p_level int64, p_generateMipMap int64, p_openGLESImage int64, p_border int64, p_flip int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_glVersion int64 = p_glVersion
    _ = l_glVersion
    var l_target int64 = p_target
    _ = l_target
    var l_level int64 = p_level
    _ = l_level
    var l_generateMipMap int64 = p_generateMipMap
    _ = l_generateMipMap
    var l_openGLESImage int64 = p_openGLESImage
    _ = l_openGLESImage
    var l_border int64 = p_border
    _ = l_border
    var l_flip int64 = p_flip
    _ = l_flip
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OpenGLGLUUtils__m_texImage2D_8__pOSIIZOIZ__xGL10_String_int_int_boolean_OpenGLBitmap_int_boolean(this int64, p_gl int64, p_glVersion int64, p_target int64, p_level int64, p_generateMipMap int64, p_bitmap int64, p_border int64, p_flip int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_glVersion int64 = p_glVersion
    _ = l_glVersion
    var l_target int64 = p_target
    _ = l_target
    var l_level int64 = p_level
    _ = l_level
    var l_generateMipMap int64 = p_generateMipMap
    _ = l_generateMipMap
    var l_bitmap int64 = p_bitmap
    _ = l_bitmap
    var l_border int64 = p_border
    _ = l_border
    var l_flip int64 = p_flip
    _ = l_flip
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

