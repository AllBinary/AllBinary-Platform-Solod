//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//  
// Generated Code Do Not Modify
// jpackage org.allbinary.image

// jclass PaintableToImageUtil extends Object
var PaintableToImageUtil__sinit int64 = 0
var PaintableToImageUtil__sv_instance int64 = 0
func PaintableToImageUtil__sget_instance() int64 {
    PaintableToImageUtil__clinit()
    return PaintableToImageUtil__sv_instance
    return 0
}
func PaintableToImageUtil__sset_instance(v int64) int64 {
    PaintableToImageUtil__clinit()
    PaintableToImageUtil__sv_instance = v
    return v
    return 0
}
func PaintableToImageUtil__clinit() int64 {
    if (PaintableToImageUtil__sinit != 0) {
        return 0
    }
    PaintableToImageUtil__sinit = 1
    Object__clinit()
    PaintableToImageUtil__sv_instance = PaintableToImageUtil__new_0()
    return 0
    return 0
}
func PaintableToImageUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func PaintableToImageUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PaintableToImageUtil__initFields(this)
    return 0
}
func PaintableToImageUtil__new_0() int64 {
    PaintableToImageUtil__clinit()
    var this int64 = jnew(jcid_PaintableToImageUtil, jsize_PaintableToImageUtil)
    _ = this
    PaintableToImageUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PaintableToImageUtil__s_getImage_3__pOII(p_paintableInterface int64, p_width int64, p_height int64) int64 {
    PaintableToImageUtil__clinit()
    var l_paintableInterface int64 = p_paintableInterface
    _ = l_paintableInterface
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        var l_image int64 = jm_get_3__hSII(GameFeatureImageCacheFactory__s_getInstance_0(), jm_getName_0(jr_classObject(jclass(PaintableToImageUtil__sget_instance()))), l_width, l_height)
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        var l_graphics int64 = jm_getGraphics_0(l_image)
        _ = l_graphics
        if (jexc != 0) {
    return 0
    }
        jm_paint_1__hO__xGraphics(l_paintableInterface, l_graphics)
        if (jexc != 0) {
    return 0
    }
        return l_image
    return 0
    return 0
}

