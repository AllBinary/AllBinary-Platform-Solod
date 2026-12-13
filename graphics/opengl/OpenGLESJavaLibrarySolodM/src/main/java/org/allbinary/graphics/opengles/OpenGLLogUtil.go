// Generated Code Do Not Modify
// jpackage org.allbinary.graphics.opengles

// jclass OpenGLLogUtil extends Object
// jfield OpenGLLogUtil MAX_TEXTURE LOG_ERROR IMAGE
var OpenGLLogUtil__sinit int64 = 0
var OpenGLLogUtil__sv_instance int64 = 0
func OpenGLLogUtil__sget_instance() int64 {
    OpenGLLogUtil__clinit()
    return OpenGLLogUtil__sv_instance
    return 0
}
func OpenGLLogUtil__sset_instance(v int64) int64 {
    OpenGLLogUtil__clinit()
    OpenGLLogUtil__sv_instance = v
    return v
    return 0
}
func OpenGLLogUtil__clinit() int64 {
    if (OpenGLLogUtil__sinit != 0) {
        return 0
    }
    OpenGLLogUtil__sinit = 1
    Object__clinit()
    OpenGLLogUtil__sv_instance = OpenGLLogUtil__new_0()
    return 0
    return 0
}
func OpenGLLogUtil__initFields(this int64) int64 {
    OpenGLLogUtil__uset_MAX_TEXTURE(this, jr_literal(&jls_941c8f5b9d43, " Max Texture Size: "))
    if (jexc != 0) {
        return 0
    }
    OpenGLLogUtil__uset_LOG_ERROR(this, jr_literal(&jls_5102b7f997fe, "logError"))
    if (jexc != 0) {
        return 0
    }
    OpenGLLogUtil__uset_IMAGE(this, jr_literal(&jls_0283e8b1c99b, " Image: "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OpenGLLogUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return OpenGLLogUtil__initFields(this)
    return 0
}
func OpenGLLogUtil__new_0() int64 {
    OpenGLLogUtil__clinit()
    var this int64 = jnew(jcid_OpenGLLogUtil, jsize_OpenGLLogUtil)
    _ = this
    OpenGLLogUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLLogUtil__s_getInstance_0() int64 {
    OpenGLLogUtil__clinit()
        return OpenGLLogUtil__sget_instance()
    return 0
    return 0
}
func OpenGLLogUtil__m_logError_1__pO(this int64, p_gl int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
        var l_error int64 = jm_glGetError_0(l_gl)
        _ = l_error
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_error != GL10__sget_GL_NO_ERROR())) {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jgetf_GL_ERROR_LABEL(OpenGLStrings__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, l_error)
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_error == 1281)) {
                jm_append_1__hS(l_stringBuffer, OpenGLLogUtil__uget_MAX_TEXTURE(this))
                if (jexc != 0) {
    return 0
    }
                var l_maxTextureSize int64 = jr_newArray(1)
                _ = l_maxTextureSize
                if (jexc != 0) {
    return 0
    }
                jm_glGetIntegerv_3__hIAI(l_gl, GL10__sget_GL_MAX_TEXTURE_SIZE(), l_maxTextureSize, 0)
                if (jexc != 0) {
    return 0
    }
                jm_appendint_1__hI(l_stringBuffer, jr_aget(l_maxTextureSize, 0))
                if (jexc != 0) {
    return 0
    }
            }
            if jt(jb(l_error == 1280)) {
                PreLogUtil__s_put_3__hSOS(jm_toString_0(l_stringBuffer), this, jgetf_SET(OpenGLStrings__s_getInstance_0()))
                if (jexc != 0) {
    return 0
    }
            } else {
                ForcedLogUtil__s_log_2__hSO(jm_toString_0(l_stringBuffer), this)
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func OpenGLLogUtil__m_logError_2__pOO(this int64, p_gl int64, p_image int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_image int64 = p_image
    _ = l_image
        var l_error int64 = jm_glGetError_0(l_gl)
        _ = l_error
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_error != GL10__sget_GL_NO_ERROR())) {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jgetf_GL_ERROR_LABEL(OpenGLStrings__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, l_error)
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_error == 1281)) {
                jm_append_1__hS(l_stringBuffer, OpenGLLogUtil__uget_MAX_TEXTURE(this))
                if (jexc != 0) {
    return 0
    }
                var l_maxTextureSize int64 = jr_newArray(1)
                _ = l_maxTextureSize
                if (jexc != 0) {
    return 0
    }
                jm_glGetIntegerv_3__hIAI(l_gl, GL10__sget_GL_MAX_TEXTURE_SIZE(), l_maxTextureSize, 0)
                if (jexc != 0) {
    return 0
    }
                jm_appendint_1__hI(l_stringBuffer, jr_aget(l_maxTextureSize, 0))
                if (jexc != 0) {
    return 0
    }
            }
            jm_append_1__hS(l_stringBuffer, OpenGLLogUtil__uget_IMAGE(this))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jm_toString_0(l_image))
            if (jexc != 0) {
    return 0
    }
            PreLogUtil__s_put_3__hSOS(jm_toString_0(l_stringBuffer), this, OpenGLLogUtil__uget_LOG_ERROR(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
var jls_941c8f5b9d43 int64 = 0
var jls_5102b7f997fe int64 = 0
var jls_0283e8b1c99b int64 = 0

