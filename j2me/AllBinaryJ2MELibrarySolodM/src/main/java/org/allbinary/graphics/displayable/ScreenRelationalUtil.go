// Generated Code Do Not Modify
// jpackage org.allbinary.graphics.displayable

// jclass ScreenRelationalUtil extends Object
var ScreenRelationalUtil__sinit int64 = 0
var ScreenRelationalUtil__sv_instance int64 = 0
func ScreenRelationalUtil__sget_instance() int64 {
    ScreenRelationalUtil__clinit()
    return ScreenRelationalUtil__sv_instance
    return 0
}
func ScreenRelationalUtil__sset_instance(v int64) int64 {
    ScreenRelationalUtil__clinit()
    ScreenRelationalUtil__sv_instance = v
    return v
    return 0
}
func ScreenRelationalUtil__clinit() int64 {
    if (ScreenRelationalUtil__sinit != 0) {
        return 0
    }
    ScreenRelationalUtil__sinit = 1
    Object__clinit()
    ScreenRelationalUtil__sv_instance = ScreenRelationalUtil__new_0()
    return 0
    return 0
}
func ScreenRelationalUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func ScreenRelationalUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ScreenRelationalUtil__initFields(this)
    return 0
}
func ScreenRelationalUtil__new_0() int64 {
    ScreenRelationalUtil__clinit()
    var this int64 = jnew(jcid_ScreenRelationalUtil, jsize_ScreenRelationalUtil)
    _ = this
    ScreenRelationalUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScreenRelationalUtil__s_getInstance_0() int64 {
    ScreenRelationalUtil__clinit()
        return ScreenRelationalUtil__sget_instance()
    return 0
    return 0
}
func ScreenRelationalUtil__m_getScaleImage_1__pO(this int64, p_image int64) int64 {
    var l_image int64 = p_image
    _ = l_image
        return jm_getScaleWH_2__hII(this, jm_getWidth_0(l_image), jm_getHeight_0(l_image))
    return 0
    return 0
}
func ScreenRelationalUtil__m_getScaleWH_2__pII(this int64, p_aWidth int64, p_aHeight int64) int64 {
    var l_aWidth int64 = p_aWidth
    _ = l_aWidth
    var l_aHeight int64 = p_aHeight
    _ = l_aHeight
        return jm_getScaleWHA_3__hIII(this, l_aWidth, l_aHeight, 20)
    return 0
    return 0
}
func ScreenRelationalUtil__m_getScaleWHA_3__pIII(this int64, p_aWidth int64, p_aHeight int64, p_add int64) int64 {
    var l_aWidth int64 = p_aWidth
    _ = l_aWidth
    var l_aHeight int64 = p_aHeight
    _ = l_aHeight
    var l_add int64 = p_add
    _ = l_add
        var l_displayInfoSingleton int64 = DisplayInfoSingleton__s_getInstance_0()
        _ = l_displayInfoSingleton
        if (jexc != 0) {
    return 0
    }
        var l_last int64 = jm_getLast_0(l_displayInfoSingleton)
        _ = l_last
        if (jexc != 0) {
    return 0
    }
        var l_width int64 = jd2f(jl2d(jr_aget(l_last, jgetf_WIDTH(l_displayInfoSingleton))))
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        var l_height int64 = jd2f(jl2d(jr_aget(l_last, jgetf_HEIGHT(l_displayInfoSingleton))))
        _ = l_height
        if (jexc != 0) {
    return 0
    }
        var l_largestSize int64 = l_width
        _ = l_largestSize
        if jt(jb(jf(l_largestSize) < jf(l_height))) {
            l_largestSize = l_height
        }
        var l_scale int64 = jd2f(jd(jf((l_largestSize)) / jf(jd2f(jl2d(l_aWidth)))))
        _ = l_scale
        return l_scale
    return 0
    return 0
}
func ScreenRelationalUtil__m_getScaledHeight_2__pII(this int64, p_aWidth int64, p_aHeight int64) int64 {
    var l_aWidth int64 = p_aWidth
    _ = l_aWidth
    var l_aHeight int64 = p_aHeight
    _ = l_aHeight
        return jr_d2i((jd2f(jd(jf(jm_getScaleWH_2__hII(this, l_aWidth, l_aHeight)) * jf(jd2f(jl2d(l_aHeight)))))))
    return 0
    return 0
}
func ScreenRelationalUtil__m_getScaledHeightAdd_3__pIII(this int64, p_aWidth int64, p_aHeight int64, p_add int64) int64 {
    var l_aWidth int64 = p_aWidth
    _ = l_aWidth
    var l_aHeight int64 = p_aHeight
    _ = l_aHeight
    var l_add int64 = p_add
    _ = l_add
        return jr_d2i((jd2f(jd(jf(jm_getScaleWHA_3__hIII(this, l_aWidth, l_aHeight, l_add)) * jf(jd2f(jl2d(l_aHeight)))))))
    return 0
    return 0
}

