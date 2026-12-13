// Generated Code Do Not Modify
// jpackage org.allbinary.device

// jclass OpenGLESNullGraphicsFactory extends Object
var OpenGLESNullGraphicsFactory__sinit int64 = 0
var OpenGLESNullGraphicsFactory__sv_instance int64 = 0
func OpenGLESNullGraphicsFactory__sget_instance() int64 {
    OpenGLESNullGraphicsFactory__clinit()
    return OpenGLESNullGraphicsFactory__sv_instance
    return 0
}
func OpenGLESNullGraphicsFactory__sset_instance(v int64) int64 {
    OpenGLESNullGraphicsFactory__clinit()
    OpenGLESNullGraphicsFactory__sv_instance = v
    return v
    return 0
}
func OpenGLESNullGraphicsFactory__clinit() int64 {
    if (OpenGLESNullGraphicsFactory__sinit != 0) {
        return 0
    }
    OpenGLESNullGraphicsFactory__sinit = 1
    Object__clinit()
    OpenGLESNullGraphicsFactory__sv_instance = OpenGLESGraphics__new_0()
    return 0
    return 0
}
func OpenGLESNullGraphicsFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func OpenGLESNullGraphicsFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return OpenGLESNullGraphicsFactory__initFields(this)
    return 0
}
func OpenGLESNullGraphicsFactory__new_0() int64 {
    OpenGLESNullGraphicsFactory__clinit()
    var this int64 = jnew(jcid_OpenGLESNullGraphicsFactory, jsize_OpenGLESNullGraphicsFactory)
    _ = this
    OpenGLESNullGraphicsFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLESNullGraphicsFactory__s_getInstance_0() int64 {
    OpenGLESNullGraphicsFactory__clinit()
        return OpenGLESNullGraphicsFactory__sget_instance()
    return 0
    return 0
}

