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
// jpackage org.allbinary.game.paint

// jclass ColorFillPaintableFactory extends Object
var ColorFillPaintableFactory__sinit int64 = 0
var ColorFillPaintableFactory__sv_instance int64 = 0
func ColorFillPaintableFactory__sget_instance() int64 {
    ColorFillPaintableFactory__clinit()
    return ColorFillPaintableFactory__sv_instance
    return 0
}
func ColorFillPaintableFactory__sset_instance(v int64) int64 {
    ColorFillPaintableFactory__clinit()
    ColorFillPaintableFactory__sv_instance = v
    return v
    return 0
}
func ColorFillPaintableFactory__clinit() int64 {
    if (ColorFillPaintableFactory__sinit != 0) {
        return 0
    }
    ColorFillPaintableFactory__sinit = 1
    Object__clinit()
    ColorFillPaintableFactory__sv_instance = ColorFillPaintableFactory__new_0()
    return 0
    return 0
}
func ColorFillPaintableFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func ColorFillPaintableFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ColorFillPaintableFactory__initFields(this)
    return 0
}
func ColorFillPaintableFactory__new_0() int64 {
    ColorFillPaintableFactory__clinit()
    var this int64 = jnew(jcid_ColorFillPaintableFactory, jsize_ColorFillPaintableFactory)
    _ = this
    ColorFillPaintableFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ColorFillPaintableFactory__s_getInstance_0() int64 {
    ColorFillPaintableFactory__clinit()
        return ColorFillPaintableFactory__sget_instance()
    return 0
    return 0
}
func ColorFillPaintableFactory__m_getInstance_2__pOZ(this int64, p_basicColor int64, p_forThreedCanvas int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    var l_forThreedCanvas int64 = p_forThreedCanvas
    _ = l_forThreedCanvas
        var l_operatingSystem int64 = jm_getOperatingSystemInstance_0(OperatingSystemFactory__s_getInstance_0())
        _ = l_operatingSystem
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isOverScan_0(l_operatingSystem)) {
            return OverScanColorFillPaintable__new_1(l_basicColor)
        } else {
            return ColorFillPaintable__new_1(l_basicColor)
        }
    return 0
    return 0
}

