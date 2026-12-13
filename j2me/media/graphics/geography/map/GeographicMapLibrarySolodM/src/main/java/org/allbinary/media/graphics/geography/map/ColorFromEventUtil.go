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
// jpackage org.allbinary.media.graphics.geography.map

// jclass ColorFromEventUtil extends Object
// jfield ColorFromEventUtil YELLOW COLOR_INT
var ColorFromEventUtil__sinit int64 = 0
var ColorFromEventUtil__sv_instance int64 = 0
func ColorFromEventUtil__sget_instance() int64 {
    ColorFromEventUtil__clinit()
    return ColorFromEventUtil__sv_instance
    return 0
}
func ColorFromEventUtil__sset_instance(v int64) int64 {
    ColorFromEventUtil__clinit()
    ColorFromEventUtil__sv_instance = v
    return v
    return 0
}
func ColorFromEventUtil__clinit() int64 {
    if (ColorFromEventUtil__sinit != 0) {
        return 0
    }
    ColorFromEventUtil__sinit = 1
    Object__clinit()
    ColorFromEventUtil__sv_instance = ColorFromEventUtil__new_0()
    return 0
    return 0
}
func ColorFromEventUtil__initFields(this int64) int64 {
    ColorFromEventUtil__uset_YELLOW(this, jgetf_YELLOW(BasicColorFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    ColorFromEventUtil__uset_COLOR_INT(this, jm_intValue_0(ColorFromEventUtil__uget_YELLOW(this)))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ColorFromEventUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ColorFromEventUtil__initFields(this)
    return 0
}
func ColorFromEventUtil__new_0() int64 {
    ColorFromEventUtil__clinit()
    var this int64 = jnew(jcid_ColorFromEventUtil, jsize_ColorFromEventUtil)
    _ = this
    ColorFromEventUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ColorFromEventUtil__s_getInstance_0() int64 {
    ColorFromEventUtil__clinit()
        return ColorFromEventUtil__sget_instance()
    return 0
    return 0
}
func ColorFromEventUtil__m_getForegroundColor_1__pO(this int64, p_gameCanvasInterface int64) int64 {
    var l_gameCanvasInterface int64 = p_gameCanvasInterface
    _ = l_gameCanvasInterface
        var l_color int64 = ColorFromEventUtil__uget_YELLOW(this)
        _ = l_color
        var l_geographicMapCompositeInterface int64 = jm_getLayerManager_0(l_gameCanvasInterface)
        _ = l_geographicMapCompositeInterface
        if (jexc != 0) {
    return 0
    }
        var l_geographicMapInterface int64 = jr_aget(jm_getGeographicMapInterface_0(l_geographicMapCompositeInterface), 0)
        _ = l_geographicMapInterface
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_geographicMapInterface != 0)) {
            var l_foregroundBasicColor int64 = jm_getForegroundBasicColor_0(l_geographicMapInterface)
            _ = l_foregroundBasicColor
            if (jexc != 0) {
    return 0
    }
            l_color = l_foregroundBasicColor
        }
        return l_color
    return 0
    return 0
}

