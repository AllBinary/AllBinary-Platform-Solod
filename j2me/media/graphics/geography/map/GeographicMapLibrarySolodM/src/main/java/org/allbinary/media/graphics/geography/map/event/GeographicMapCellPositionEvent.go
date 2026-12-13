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
// jpackage org.allbinary.media.graphics.geography.map.event

// jclass GeographicMapCellPositionEvent extends AllBinaryEventObject
// jfield GeographicMapCellPositionEvent geographicMapCellPosition
var GeographicMapCellPositionEvent__sinit int64 = 0
func GeographicMapCellPositionEvent__clinit() int64 {
    if (GeographicMapCellPositionEvent__sinit != 0) {
        return 0
    }
    GeographicMapCellPositionEvent__sinit = 1
    AllBinaryEventObject__clinit()
    return 0
    return 0
}
func GeographicMapCellPositionEvent__initFields(this int64) int64 {
    GeographicMapCellPositionEvent__uset_geographicMapCellPosition(this, jgetf_NONE(CellPositionFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GeographicMapCellPositionEvent__init_2(this int64, p_anyType int64, p_geographicMapCellPosition int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        AllBinaryEventObject__init_1(this, l_anyType)
        if (jexc != 0) {
    return 0
    }
        GeographicMapCellPositionEvent__initFields(this)
        GeographicMapCellPositionEvent__uset_geographicMapCellPosition(this, l_geographicMapCellPosition)
    return 0
    return 0
}
func GeographicMapCellPositionEvent__new_2(p_anyType int64, p_geographicMapCellPosition int64) int64 {
    GeographicMapCellPositionEvent__clinit()
    var this int64 = jnew(jcid_GeographicMapCellPositionEvent, jsize_GeographicMapCellPositionEvent)
    _ = this
    GeographicMapCellPositionEvent__init_2(this, p_anyType, p_geographicMapCellPosition)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GeographicMapCellPositionEvent__m_init_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        jm_setSource_1__hO__xAny(this, l_anyType)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GeographicMapCellPositionEvent__m_setGeographicMapCellPosition_1__pO(this int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        GeographicMapCellPositionEvent__uset_geographicMapCellPosition(this, l_geographicMapCellPosition)
    return 0
    return 0
}
func GeographicMapCellPositionEvent__m_getGeographicMapCellPosition_0(this int64) int64 {
        return GeographicMapCellPositionEvent__uget_geographicMapCellPosition(this)
    return 0
    return 0
}
func GeographicMapCellPositionEvent__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c1c1520132c8, "CellPositionEvent: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8ba1785804bd, "\x0aGeographicMapCellPosition: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(StringUtil__s_getInstance_0(), jm_getGeographicMapCellPosition_0(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_c1c1520132c8 int64 = 0
var jls_8ba1785804bd int64 = 0

