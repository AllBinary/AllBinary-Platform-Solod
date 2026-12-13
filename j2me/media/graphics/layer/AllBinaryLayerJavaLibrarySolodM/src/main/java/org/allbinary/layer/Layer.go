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
// jpackage org.allbinary.layer

// jclass Layer extends Object
// jfield Layer logUtil x y z width height visible
var Layer__sinit int64 = 0
var Layer__sv_ID int64 = 0
func Layer__sget_ID() int64 {
    Layer__clinit()
    return Layer__sv_ID
    return 0
}
func Layer__sset_ID(v int64) int64 {
    Layer__clinit()
    Layer__sv_ID = v
    return v
    return 0
}
func Layer__clinit() int64 {
    if (Layer__sinit != 0) {
        return 0
    }
    Layer__sinit = 1
    Object__clinit()
    Layer__sv_ID = jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 0)
    return 0
    return 0
}
func Layer__initFields(this int64) int64 {
    Layer__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    Layer__uset_z(this, 3)
    if (jexc != 0) {
        return 0
    }
    Layer__uset_visible(this, 1)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func Layer__init_2(this int64, p_width int64, p_height int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    Layer__initFields(this)
        jm_setLayerWidth_1__hI(this, l_width)
        if (jexc != 0) {
    return 0
    }
        jm_setLayerHeight_1__hI(this, l_height)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Layer__new_2(p_width int64, p_height int64) int64 {
    Layer__clinit()
    var this int64 = jnew(jcid_Layer, jsize_Layer)
    _ = this
    Layer__init_2(this, p_width, p_height)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Layer__m_setPosition_3__pIII(this int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
        Layer__uset_x(this, l_x)
        Layer__uset_y(this, l_y)
        Layer__uset_z(this, l_z)
    return 0
    return 0
}
func Layer__m_moveDXY_2__pII(this int64, p_dx int64, p_dy int64) int64 {
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        Layer__uset_x(this, ji(Layer__uget_x(this) + l_dx))
        Layer__uset_y(this, ji(Layer__uget_y(this) + l_dy))
    return 0
    return 0
}
func Layer__m_moveDXYZ_3__pIII(this int64, p_dx int64, p_dy int64, p_dz int64) int64 {
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
    var l_dz int64 = p_dz
    _ = l_dz
        Layer__uset_x(this, ji(Layer__uget_x(this) + l_dx))
        Layer__uset_y(this, ji(Layer__uget_y(this) + l_dy))
        Layer__uset_z(this, ji(Layer__uget_z(this) + l_dz))
    return 0
    return 0
}
func Layer__m_getXP_0(this int64) int64 {
        return Layer__uget_x(this)
    return 0
    return 0
}
func Layer__m_getYP_0(this int64) int64 {
        return Layer__uget_y(this)
    return 0
    return 0
}
func Layer__m_getZP_0(this int64) int64 {
        return Layer__uget_z(this)
    return 0
    return 0
}
func Layer__m_getWidth_0(this int64) int64 {
        return Layer__uget_width(this)
    return 0
    return 0
}
func Layer__m_getHeight_0(this int64) int64 {
        return Layer__uget_height(this)
    return 0
    return 0
}
func Layer__m_getDepth_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func Layer__m_setVisible_1__pZ(this int64, p_visible int64) int64 {
    var l_visible int64 = p_visible
    _ = l_visible
        Layer__uset_visible(this, l_visible)
    return 0
    return 0
}
func Layer__m_isVisible_0(this int64) int64 {
        return Layer__uget_visible(this)
    return 0
    return 0
}
func Layer__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        var l_canvasStrings int64 = CanvasStrings__s_getInstance_0()
        _ = l_canvasStrings
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Layer__uget_logUtil(this), jgetf_NOT_IMPLEMENTED(l_commonStrings), this, jgetf_PAINT(l_canvasStrings))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Layer__m_setLayerWidth_1__pI(this int64, p_width int64) int64 {
    var l_width int64 = p_width
    _ = l_width
        if jt(jb(l_width < 0)) {
            jthrow(IllegalArgumentException__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        Layer__uset_width(this, l_width)
    return 0
    return 0
}
func Layer__m_setLayerHeight_1__pI(this int64, p_height int64) int64 {
    var l_height int64 = p_height
    _ = l_height
        if jt(jb(l_height < 0)) {
            jthrow(IllegalArgumentException__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        Layer__uset_height(this, l_height)
    return 0
    return 0
}
func Layer__m_toStringAppend_1__pO(this int64, p_stringBuffer int64) int64 {
    var l_stringBuffer int64 = p_stringBuffer
    _ = l_stringBuffer
    return 0
    return 0
}

