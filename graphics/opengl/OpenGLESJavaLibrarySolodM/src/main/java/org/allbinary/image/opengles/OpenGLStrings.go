// Generated Code Do Not Modify
// jpackage org.allbinary.image.opengles

// jclass OpenGLStrings extends Object
// jfield OpenGLStrings GL_ERROR_LABEL SET
var OpenGLStrings__sinit int64 = 0
var OpenGLStrings__sv_instance int64 = 0
func OpenGLStrings__sget_instance() int64 {
    OpenGLStrings__clinit()
    return OpenGLStrings__sv_instance
    return 0
}
func OpenGLStrings__sset_instance(v int64) int64 {
    OpenGLStrings__clinit()
    OpenGLStrings__sv_instance = v
    return v
    return 0
}
func OpenGLStrings__clinit() int64 {
    if (OpenGLStrings__sinit != 0) {
        return 0
    }
    OpenGLStrings__sinit = 1
    Object__clinit()
    OpenGLStrings__sv_instance = OpenGLStrings__new_0()
    return 0
    return 0
}
func OpenGLStrings__initFields(this int64) int64 {
    OpenGLStrings__uset_GL_ERROR_LABEL(this, jr_literal(&jls_ae2197e3037a, "GLError: "))
    if (jexc != 0) {
        return 0
    }
    OpenGLStrings__uset_SET(this, jr_literal(&jls_c8c73baf7395, "set(GL10)"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OpenGLStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return OpenGLStrings__initFields(this)
    return 0
}
func OpenGLStrings__new_0() int64 {
    OpenGLStrings__clinit()
    var this int64 = jnew(jcid_OpenGLStrings, jsize_OpenGLStrings)
    _ = this
    OpenGLStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLStrings__s_getInstance_0() int64 {
    OpenGLStrings__clinit()
        return OpenGLStrings__sget_instance()
    return 0
    return 0
}
var jls_ae2197e3037a int64 = 0
var jls_c8c73baf7395 int64 = 0

