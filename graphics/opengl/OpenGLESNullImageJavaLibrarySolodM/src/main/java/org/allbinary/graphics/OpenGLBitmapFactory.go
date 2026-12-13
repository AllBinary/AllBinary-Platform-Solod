// Generated Code Do Not Modify
// jpackage org.allbinary.graphics

// jclass OpenGLBitmapFactory extends PlatformBitmapBaseFactory
// jfield OpenGLBitmapFactory ARGB_8888
var OpenGLBitmapFactory__sinit int64 = 0
var OpenGLBitmapFactory__sv_instance int64 = 0
func OpenGLBitmapFactory__sget_instance() int64 {
    OpenGLBitmapFactory__clinit()
    return OpenGLBitmapFactory__sv_instance
    return 0
}
func OpenGLBitmapFactory__sset_instance(v int64) int64 {
    OpenGLBitmapFactory__clinit()
    OpenGLBitmapFactory__sv_instance = v
    return v
    return 0
}
func OpenGLBitmapFactory__clinit() int64 {
    if (OpenGLBitmapFactory__sinit != 0) {
        return 0
    }
    OpenGLBitmapFactory__sinit = 1
    PlatformBitmapBaseFactory__clinit()
    OpenGLBitmapFactory__sv_instance = OpenGLBitmapFactory__new_0()
    return 0
    return 0
}
func OpenGLBitmapFactory__initFields(this int64) int64 {
    OpenGLBitmapFactory__uset_ARGB_8888(this, OpenGLBitmapConfig__new_1(jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OpenGLBitmapFactory__init_0(this int64) int64 {
    PlatformBitmapBaseFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return OpenGLBitmapFactory__initFields(this)
    return 0
}
func OpenGLBitmapFactory__new_0() int64 {
    OpenGLBitmapFactory__clinit()
    var this int64 = jnew(jcid_OpenGLBitmapFactory, jsize_OpenGLBitmapFactory)
    _ = this
    OpenGLBitmapFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLBitmapFactory__s_getInstance_0() int64 {
    OpenGLBitmapFactory__clinit()
        return OpenGLBitmapFactory__sget_instance()
    return 0
    return 0
}
func OpenGLBitmapFactory__m_createBitmap_3__pIIO(this int64, p_width int64, p_height int64, p_config int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_config int64 = p_config
    _ = l_config
        return OpenGLBitmap__new_1(jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
    return 0
    return 0
}
func OpenGLBitmapFactory__m_decodeStream_1__pO(this int64, p_inputStream int64) int64 {
    var l_inputStream int64 = p_inputStream
    _ = l_inputStream
        return OpenGLBitmap__new_1(jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
    return 0
    return 0
}
func OpenGLBitmapFactory__m_createBitmap_1__pO(this int64, p_image int64) int64 {
    var l_image int64 = p_image
    _ = l_image
        return OpenGLBitmap__new_1(jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
    return 0
    return 0
}

