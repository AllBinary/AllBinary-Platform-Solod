// Generated Code Do Not Modify
// jpackage org.allbinary.graphics.opengles

// jclass NullOpenGLProcessorFactory extends Object
var NullOpenGLProcessorFactory__sinit int64 = 0
var NullOpenGLProcessorFactory__sv_instance int64 = 0
func NullOpenGLProcessorFactory__sget_instance() int64 {
    NullOpenGLProcessorFactory__clinit()
    return NullOpenGLProcessorFactory__sv_instance
    return 0
}
func NullOpenGLProcessorFactory__sset_instance(v int64) int64 {
    NullOpenGLProcessorFactory__clinit()
    NullOpenGLProcessorFactory__sv_instance = v
    return v
    return 0
}
func NullOpenGLProcessorFactory__clinit() int64 {
    if (NullOpenGLProcessorFactory__sinit != 0) {
        return 0
    }
    NullOpenGLProcessorFactory__sinit = 1
    Object__clinit()
    NullOpenGLProcessorFactory__sv_instance = OpenGLProcessor__new_0()
    return 0
    return 0
}
func NullOpenGLProcessorFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func NullOpenGLProcessorFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NullOpenGLProcessorFactory__initFields(this)
    return 0
}
func NullOpenGLProcessorFactory__new_0() int64 {
    NullOpenGLProcessorFactory__clinit()
    var this int64 = jnew(jcid_NullOpenGLProcessorFactory, jsize_NullOpenGLProcessorFactory)
    _ = this
    NullOpenGLProcessorFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullOpenGLProcessorFactory__s_getInstance_0() int64 {
    NullOpenGLProcessorFactory__clinit()
        return NullOpenGLProcessorFactory__sget_instance()
    return 0
    return 0
}

