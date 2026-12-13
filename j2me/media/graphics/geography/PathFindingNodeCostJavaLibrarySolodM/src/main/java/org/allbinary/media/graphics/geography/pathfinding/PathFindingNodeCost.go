//
// AllBinary Open License Version 1
// Copyright (c) 2006 AllBinary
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

// jclass PathFindingNodeCost extends PathFindingNode implements Comparable
// jfield PathFindingNodeCost commonSeps pathFindingNodeCostInfoP
var PathFindingNodeCost__sinit int64 = 0
var PathFindingNodeCost__sv_NULL_PATH_FINDING_NODE_COST_ARRAY_ARRAY int64 = 0
func PathFindingNodeCost__sget_NULL_PATH_FINDING_NODE_COST_ARRAY_ARRAY() int64 {
    PathFindingNodeCost__clinit()
    return PathFindingNodeCost__sv_NULL_PATH_FINDING_NODE_COST_ARRAY_ARRAY
    return 0
}
func PathFindingNodeCost__sset_NULL_PATH_FINDING_NODE_COST_ARRAY_ARRAY(v int64) int64 {
    PathFindingNodeCost__clinit()
    PathFindingNodeCost__sv_NULL_PATH_FINDING_NODE_COST_ARRAY_ARRAY = v
    return v
    return 0
}
func PathFindingNodeCost__clinit() int64 {
    if (PathFindingNodeCost__sinit != 0) {
        return 0
    }
    PathFindingNodeCost__sinit = 1
    PathFindingNode__clinit()
    PathFindingNodeCost__sv_NULL_PATH_FINDING_NODE_COST_ARRAY_ARRAY = jr_newArray2(0, 0)
    return 0
    return 0
}
func PathFindingNodeCost__initFields(this int64) int64 {
    PathFindingNodeCost__uset_commonSeps(this, CommonSeps__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PathFindingNodeCost__init_3(this int64, p_parent int64, p_geographicMapCellPosition int64, p_pathFindingNodeCostInfo int64) int64 {
    var l_parent int64 = p_parent
    _ = l_parent
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
    var l_pathFindingNodeCostInfo int64 = p_pathFindingNodeCostInfo
    _ = l_pathFindingNodeCostInfo
        PathFindingNode__init_2(this, l_parent, l_geographicMapCellPosition)
        if (jexc != 0) {
    return 0
    }
        PathFindingNodeCost__initFields(this)
        PathFindingNodeCost__uset_pathFindingNodeCostInfoP(this, l_pathFindingNodeCostInfo)
        if jt(jb(PathFindingNodeCost__uget_geographicMapCellPosition(this) == 0)) {
            jthrow(Exception__new_1(jr_literal(&jls_7aaed2d01e95, "No GeographicMapCellPosition")))
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(jm_getPathFindingNodeCostInfo_0(this) == 0)) {
            jthrow(Exception__new_1(jr_literal(&jls_0e9ec7719d76, "No PathFindingNodeCostInfo")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func PathFindingNodeCost__new_3(p_parent int64, p_geographicMapCellPosition int64, p_pathFindingNodeCostInfo int64) int64 {
    PathFindingNodeCost__clinit()
    var this int64 = jnew(jcid_PathFindingNodeCost, jsize_PathFindingNodeCost)
    _ = this
    PathFindingNodeCost__init_3(this, p_parent, p_geographicMapCellPosition, p_pathFindingNodeCostInfo)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PathFindingNodeCost__m_getPathFindingNodeCostInfo_0(this int64) int64 {
        return PathFindingNodeCost__uget_pathFindingNodeCostInfoP(this)
    return 0
    return 0
}
func PathFindingNodeCost__m_setPathFindingNodeCostInfo_1__pO(this int64, p_pathFindingNodeCostInfo int64) int64 {
    var l_pathFindingNodeCostInfo int64 = p_pathFindingNodeCostInfo
    _ = l_pathFindingNodeCostInfo
        PathFindingNodeCost__uset_pathFindingNodeCostInfoP(this, l_pathFindingNodeCostInfo)
    return 0
    return 0
}
func PathFindingNodeCost__m_compareTo_1__pO(this int64, p_pathFindingNodeCost int64) int64 {
    var l_pathFindingNodeCost int64 = p_pathFindingNodeCost
    _ = l_pathFindingNodeCost
        return jm_compareTo_1__hU(PathFindingNodeCost__uget_pathFindingNodeCostInfoP(this), jgetf_pathFindingNodeCostInfoP(l_pathFindingNodeCost))
    return 0
    return 0
}
func PathFindingNodeCost__m_toString_0(this int64) int64 {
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
        jm_append_1__hS(l_stringBuffer, jm_toString_0(jm_getPathFindingNodeCostInfo_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_dbf252d97931, " Path: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(PathFindingNodeCost__uget_geographicMapCellPosition(this)))
        if (jexc != 0) {
    return 0
    }
        var l_pathFindingNode int64 = PathFindingNodeCost__uget_parent(this)
        _ = l_pathFindingNode
        for jt(jb(l_pathFindingNode != 0)) {
            jm_append_1__hS(l_stringBuffer, jm_toString_0(jgetf_geographicMapCellPosition(l_pathFindingNode)))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jgetf_SPACE(PathFindingNodeCost__uget_commonSeps(this)))
            if (jexc != 0) {
    break
    }
            l_pathFindingNode = jgetf_parent(l_pathFindingNode)
        }
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_7aaed2d01e95 int64 = 0
var jls_0e9ec7719d76 int64 = 0
var jls_dbf252d97931 int64 = 0

