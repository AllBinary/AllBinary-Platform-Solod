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
// jpackage org.allbinary.input.motion.button

// jclass TouchButtonsMappingPaintable extends Paintable
// jfield TouchButtonsMappingPaintable logUtil foregroundColor paintableTable touchButtonLocationHelper
var TouchButtonsMappingPaintable__sinit int64 = 0
func TouchButtonsMappingPaintable__clinit() int64 {
    if (TouchButtonsMappingPaintable__sinit != 0) {
        return 0
    }
    TouchButtonsMappingPaintable__sinit = 1
    Paintable__clinit()
    return 0
    return 0
}
func TouchButtonsMappingPaintable__initFields(this int64) int64 {
    TouchButtonsMappingPaintable__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    TouchButtonsMappingPaintable__uset_paintableTable(this, jr_newArray2(0, 0))
    if (jexc != 0) {
        return 0
    }
    TouchButtonsMappingPaintable__uset_touchButtonLocationHelper(this, TouchButtonLocationHelper__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TouchButtonsMappingPaintable__init_1(this int64, p_basicColor int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    Paintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TouchButtonsMappingPaintable__initFields(this)
        TouchButtonsMappingPaintable__uset_foregroundColor(this, jm_intValue_0(l_basicColor))
        if (jexc != 0) {
    return 0
    }
        jm_init_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TouchButtonsMappingPaintable__new_1(p_basicColor int64) int64 {
    TouchButtonsMappingPaintable__clinit()
    var this int64 = jnew(jcid_TouchButtonsMappingPaintable, jsize_TouchButtonsMappingPaintable)
    _ = this
    TouchButtonsMappingPaintable__init_1(this, p_basicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TouchButtonsMappingPaintable__m_init_0(this int64) int64 {
        for {
            TouchButtonsMappingPaintable__uset_paintableTable(this, jm_createPaintableTable_0(this))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(TouchButtonsMappingPaintable__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_ec2d23c25f89, "updateRectangle"), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TouchButtonsMappingPaintable__m_createPaintableTable_0(this int64) int64 {
        var l_totalColumns int64 = jm_getTotalColumns_0(TouchButtonsMappingPaintable__uget_touchButtonLocationHelper(this))
        _ = l_totalColumns
        if (jexc != 0) {
    return 0
    }
        var l_totalRows int64 = jm_getTotalRows_0(TouchButtonsMappingPaintable__uget_touchButtonLocationHelper(this))
        _ = l_totalRows
        if (jexc != 0) {
    return 0
    }
        var l_paintableTable int64 = jr_newArray2(l_totalColumns, l_totalRows)
        _ = l_paintableTable
        if (jexc != 0) {
    return 0
    }
        var l_cellPositionFactory int64 = CellPositionFactory__s_getInstance_0()
        _ = l_cellPositionFactory
        if (jexc != 0) {
    return 0
    }
        var l_commonButtons int64 = CommonButtons__s_getInstance_0()
        _ = l_commonButtons
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(l_totalColumns - 1)
        _ = l_index
            var jfirst_N70404 bool = true
_ = jfirst_N70404
            for {
                if (!jfirst_N70404) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N70404 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            {
                var l_rowIndex int64 = ji(l_totalRows - 1)
            _ = l_rowIndex
                var jfirst_N70412 bool = true
_ = jfirst_N70412
                for {
                    if (!jfirst_N70412) {
                        l_rowIndex = ji(l_rowIndex - 1)
                    }
                    jfirst_N70412 = false
                    if (!jt(jb(l_rowIndex >= 0))) {
                        break
                    }
                jr_aset(jr_aget(TouchButtonsMappingPaintable__uget_paintableTable(this), l_index), l_rowIndex, TouchButton__s_createButton_6__hUUUUII(jgetf_NONE(BasicTouchInputFactory__s_getInstance_0()), TouchButtonBlankResource__s_getInstance_0(), jgetf_NORMAL_BUTTON(l_commonButtons), jm_getInstanceColRow_2__hII(l_cellPositionFactory, l_index, l_rowIndex), jm_getColumnsRemainderHalf_0(TouchButtonsMappingPaintable__uget_touchButtonLocationHelper(this)), jm_getRowsRemainderHalf_0(TouchButtonsMappingPaintable__uget_touchButtonLocationHelper(this))))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_paintableTable
    return 0
    return 0
}
func TouchButtonsMappingPaintable__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_totalColumns int64 = jm_getTotalColumns_0(TouchButtonsMappingPaintable__uget_touchButtonLocationHelper(this))
        _ = l_totalColumns
        if (jexc != 0) {
    return 0
    }
        var l_totalRows int64 = jm_getTotalRows_0(TouchButtonsMappingPaintable__uget_touchButtonLocationHelper(this))
        _ = l_totalRows
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(l_totalColumns - 1)
        _ = l_index
            var jfirst_N70909 bool = true
_ = jfirst_N70909
            for {
                if (!jfirst_N70909) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N70909 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            {
                var l_rowIndex int64 = ji(l_totalRows - 1)
            _ = l_rowIndex
                var jfirst_N70917 bool = true
_ = jfirst_N70917
                for {
                    if (!jfirst_N70917) {
                        l_rowIndex = ji(l_rowIndex - 1)
                    }
                    jfirst_N70917 = false
                    if (!jt(jb(l_rowIndex >= 0))) {
                        break
                    }
                jm_paint_1__hO__xGraphics(jr_aget(jr_aget(TouchButtonsMappingPaintable__uget_paintableTable(this), l_index), l_rowIndex), l_graphics)
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_ec2d23c25f89 int64 = 0

