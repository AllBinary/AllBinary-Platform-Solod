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
// jpackage org.allbinary.graphics

// jclass Rectangle extends Object
// jfield Rectangle point width height
var Rectangle__sinit int64 = 0
func Rectangle__clinit() int64 {
    if (Rectangle__sinit != 0) {
        return 0
    }
    Rectangle__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func Rectangle__initFields(this int64) int64 {
    return 0
    return 0
}
func Rectangle__init_3(this int64, p_point int64, p_width int64, p_height int64) int64 {
    var l_point int64 = p_point
    _ = l_point
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    Rectangle__initFields(this)
        Rectangle__uset_point(this, l_point)
        Rectangle__uset_width(this, l_width)
        Rectangle__uset_height(this, l_height)
    return 0
    return 0
}
func Rectangle__new_3(p_point int64, p_width int64, p_height int64) int64 {
    Rectangle__clinit()
    var this int64 = jnew(jcid_Rectangle, jsize_Rectangle)
    _ = this
    Rectangle__init_3(this, p_point, p_width, p_height)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Rectangle__m_getPoint_0(this int64) int64 {
        return Rectangle__uget_point(this)
    return 0
    return 0
}
func Rectangle__m_setPoint_1__pO(this int64, p_point int64) int64 {
    var l_point int64 = p_point
    _ = l_point
        Rectangle__uset_point(this, l_point)
    return 0
    return 0
}
func Rectangle__m_getMaxX_0(this int64) int64 {
        return ji(jm_getX_0(Rectangle__uget_point(this)) + Rectangle__uget_width(this))
    return 0
    return 0
}
func Rectangle__m_getMaxY_0(this int64) int64 {
        return ji(jm_getY_0(Rectangle__uget_point(this)) + Rectangle__uget_height(this))
    return 0
    return 0
}
func Rectangle__m_getWidth_0(this int64) int64 {
        return Rectangle__uget_width(this)
    return 0
    return 0
}
func Rectangle__m_setWidth_1__pI(this int64, p_width int64) int64 {
    var l_width int64 = p_width
    _ = l_width
        Rectangle__uset_width(this, l_width)
    return 0
    return 0
}
func Rectangle__m_getHeight_0(this int64) int64 {
        return Rectangle__uget_height(this)
    return 0
    return 0
}
func Rectangle__m_setHeight_1__pI(this int64, p_height int64) int64 {
    var l_height int64 = p_height
    _ = l_height
        Rectangle__uset_height(this, l_height)
    return 0
    return 0
}
func Rectangle__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(jm_getPoint_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_WIDTH_LABEL(CommonLabels__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_getWidth_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_HEIGHT_LABEL(CommonLabels__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_getHeight_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_483b1677be63, " MaxX: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_getMaxX_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ac3d86fd115e, " MaxY: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_getMaxY_0(this))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_483b1677be63 int64 = 0
var jls_ac3d86fd115e int64 = 0

