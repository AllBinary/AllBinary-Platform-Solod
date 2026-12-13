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
// jpackage org.allbinary.game.layer.hud.basic

// jclass PositionWidget extends BasicHud
// jfield PositionWidget position positionString
var PositionWidget__sinit int64 = 0
func PositionWidget__clinit() int64 {
    if (PositionWidget__sinit != 0) {
        return 0
    }
    PositionWidget__sinit = 1
    BasicHud__clinit()
    return 0
    return 0
}
func PositionWidget__initFields(this int64) int64 {
    PositionWidget__uset_positionString(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PositionWidget__init_4(this int64, p_position int64, p_location int64, p_direction int64, p_basicColor int64) int64 {
    var l_position int64 = p_position
    _ = l_position
    var l_location int64 = p_location
    _ = l_location
    var l_direction int64 = p_direction
    _ = l_direction
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        BasicHud__init_4(this, l_location, l_direction, 2, l_basicColor)
        if (jexc != 0) {
    return 0
    }
        PositionWidget__initFields(this)
        PositionWidget__uset_updateMaxHeight(this, 10)
        PositionWidget__uset_updateMaxWidth(this, 40)
    return 0
    return 0
}
func PositionWidget__new_4(p_position int64, p_location int64, p_direction int64, p_basicColor int64) int64 {
    PositionWidget__clinit()
    var this int64 = jnew(jcid_PositionWidget, jsize_PositionWidget)
    _ = this
    PositionWidget__init_4(this, p_position, p_location, p_direction, p_basicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PositionWidget__m_get_0(this int64) int64 {
        return PositionWidget__uget_position(this)
    return 0
    return 0
}
func PositionWidget__m_set_1__pI(this int64, p_position int64) int64 {
    var l_position int64 = p_position
    _ = l_position
        PositionWidget__uset_position(this, l_position)
        PositionWidget__uset_positionString(this, PositionWidget__s_toString_1__hI(jm_get_0(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PositionWidget__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        BasicHud__m_paintString_2__hOS__xGraphics_String(this, l_graphics, PositionWidget__uget_positionString(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PositionWidget__s_toString_1__pI(p_position int64) int64 {
    PositionWidget__clinit()
    var l_position int64 = p_position
    _ = l_position
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_strOfLong(l_position))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_position == 1)) {
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_dd7017624613, "st"))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_position == 2)) {
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a1828b9e3711, "nd"))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_position == 3)) {
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fedffe6ae547, "rd"))
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_627e8df09b4c, "th"))
            if (jexc != 0) {
    return 0
    }
        }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_dd7017624613 int64 = 0
var jls_a1828b9e3711 int64 = 0
var jls_fedffe6ae547 int64 = 0
var jls_627e8df09b4c int64 = 0

