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

// jclass PathFindingNodeCostInfo extends Object implements Comparable
// jfield PathFindingNodeCostInfo pathFindingNodeCostInfoData costFromStartP costToEndP totalCostP
var PathFindingNodeCostInfo__sinit int64 = 0
func PathFindingNodeCostInfo__clinit() int64 {
    if (PathFindingNodeCostInfo__sinit != 0) {
        return 0
    }
    PathFindingNodeCostInfo__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func PathFindingNodeCostInfo__initFields(this int64) int64 {
    PathFindingNodeCostInfo__uset_pathFindingNodeCostInfoData(this, PathFindingNodeCostInfoData__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PathFindingNodeCostInfo__init_2(this int64, p_costFromStart int64, p_costToGoal int64) int64 {
    var l_costFromStart int64 = p_costFromStart
    _ = l_costFromStart
    var l_costToGoal int64 = p_costToGoal
    _ = l_costToGoal
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PathFindingNodeCostInfo__initFields(this)
        PathFindingNodeCostInfo__uset_costFromStartP(this, l_costFromStart)
        PathFindingNodeCostInfo__uset_costToEndP(this, l_costToGoal)
        jm_setCalculatedTotalCost_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PathFindingNodeCostInfo__new_2(p_costFromStart int64, p_costToGoal int64) int64 {
    PathFindingNodeCostInfo__clinit()
    var this int64 = jnew(jcid_PathFindingNodeCostInfo, jsize_PathFindingNodeCostInfo)
    _ = this
    PathFindingNodeCostInfo__init_2(this, p_costFromStart, p_costToGoal)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PathFindingNodeCostInfo__m_setCostToEnd_1__pL(this int64, p_costToEnd int64) int64 {
    var l_costToEnd int64 = p_costToEnd
    _ = l_costToEnd
        PathFindingNodeCostInfo__uset_costToEndP(this, l_costToEnd)
    return 0
    return 0
}
func PathFindingNodeCostInfo__m_setTotalCost_1__pL(this int64, p_totalCost int64) int64 {
    var l_totalCost int64 = p_totalCost
    _ = l_totalCost
        PathFindingNodeCostInfo__uset_totalCostP(this, l_totalCost)
    return 0
    return 0
}
func PathFindingNodeCostInfo__m_setCalculatedTotalCost_0(this int64) int64 {
        PathFindingNodeCostInfo__uset_totalCostP(this, jladd(PathFindingNodeCostInfo__uget_costFromStartP(this), PathFindingNodeCostInfo__uget_costToEndP(this)))
        if jt(jb(PathFindingNodeCostInfo__uget_totalCostP(this) > jgetf_MAX_NODE_COST(PathFindingNodeCostInfo__uget_pathFindingNodeCostInfoData(this)))) {
            jthrow(Exception__new_1(jr_literal(&jls_2426f0239c16, "Max Cost Exceeded")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func PathFindingNodeCostInfo__m_setCostFromStart_1__pL(this int64, p_cost int64) int64 {
    var l_cost int64 = p_cost
    _ = l_cost
        PathFindingNodeCostInfo__uset_costFromStartP(this, l_cost)
    return 0
    return 0
}
func PathFindingNodeCostInfo__m_addCostFromStart_1__pL(this int64, p_cost int64) int64 {
    var l_cost int64 = p_cost
    _ = l_cost
        PathFindingNodeCostInfo__uset_costFromStartP(this, jladd(PathFindingNodeCostInfo__uget_costFromStartP(this), l_cost))
    return 0
    return 0
}
func PathFindingNodeCostInfo__m_compareTo_1__pO(this int64, p_pathFindingNodeCostInfo int64) int64 {
    var l_pathFindingNodeCostInfo int64 = p_pathFindingNodeCostInfo
    _ = l_pathFindingNodeCostInfo
        if jt(jb(PathFindingNodeCostInfo__uget_totalCostP(this) < jgetf_totalCostP(l_pathFindingNodeCostInfo))) {
            return (-1)
        } else if jt(jb(PathFindingNodeCostInfo__uget_totalCostP(this) > jgetf_totalCostP(l_pathFindingNodeCostInfo))) {
            return 1
        }
        return 0
    return 0
    return 0
}
func PathFindingNodeCostInfo__m_toString_0(this int64) int64 {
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
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7d09cfccdab8, "CostFromStart: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendlong_1__hL(l_stringBuffer, PathFindingNodeCostInfo__uget_costFromStartP(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0a9ea2435e0a, " CostToEnd: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendlong_1__hL(l_stringBuffer, PathFindingNodeCostInfo__uget_costToEndP(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3d7e10be250e, " TotalCost: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendlong_1__hL(l_stringBuffer, PathFindingNodeCostInfo__uget_totalCostP(this))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_2426f0239c16 int64 = 0
var jls_7d09cfccdab8 int64 = 0
var jls_0a9ea2435e0a int64 = 0
var jls_3d7e10be250e int64 = 0

