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
// jpackage org.allbinary.media.graphics.geography.pathfinding

// jclass PathFindingNode extends Object
// jfield PathFindingNode parent geographicMapCellPosition
var PathFindingNode__sinit int64 = 0
func PathFindingNode__clinit() int64 {
    if (PathFindingNode__sinit != 0) {
        return 0
    }
    PathFindingNode__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func PathFindingNode__initFields(this int64) int64 {
    PathFindingNode__uset_parent(this, jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    PathFindingNode__uset_geographicMapCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PathFindingNode__init_2(this int64, p_parent int64, p_geographicMapCellPosition int64) int64 {
    var l_parent int64 = p_parent
    _ = l_parent
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PathFindingNode__initFields(this)
        PathFindingNode__uset_parent(this, l_parent)
        jm_setGeographicMapCellPositionP_1__hO__xGeographicMapCellPosition(this, l_geographicMapCellPosition)
        if (jexc != 0) {
    return 0
    }
        if jt(jb(PathFindingNode__uget_geographicMapCellPosition(this) == SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) {
            jthrow(Exception__new_1(jr_literal(&jls_7aaed2d01e95, "No GeographicMapCellPosition")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func PathFindingNode__new_2(p_parent int64, p_geographicMapCellPosition int64) int64 {
    PathFindingNode__clinit()
    var this int64 = jnew(jcid_PathFindingNode, jsize_PathFindingNode)
    _ = this
    PathFindingNode__init_2(this, p_parent, p_geographicMapCellPosition)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PathFindingNode__m_getParentP_0(this int64) int64 {
        return PathFindingNode__uget_parent(this)
    return 0
    return 0
}
func PathFindingNode__m_setGeographicMapCellPositionP_1__pO(this int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        PathFindingNode__uset_geographicMapCellPosition(this, l_geographicMapCellPosition)
    return 0
    return 0
}
func PathFindingNode__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_classNameOf(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COLON_SEP(CommonLabels__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_dbf252d97931, " Path: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(PathFindingNode__uget_geographicMapCellPosition(this)))
        if (jexc != 0) {
    return 0
    }
        var l_pathFindingNode int64 = jm_getParentP_0(this)
        _ = l_pathFindingNode
        if (jexc != 0) {
    return 0
    }
        for jt(jb(l_pathFindingNode != 0)) {
            jm_append_1__hS(l_stringBuffer, jm_toString_0(jgetf_geographicMapCellPosition(l_pathFindingNode)))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
            if (jexc != 0) {
    break
    }
            l_pathFindingNode = jm_getParentP_0(l_pathFindingNode)
            if (jexc != 0) {
    break
    }
        }
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_7aaed2d01e95 int64 = 0
var jls_dbf252d97931 int64 = 0

