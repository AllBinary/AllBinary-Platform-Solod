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

// jclass PathFindingNodeCostInfoData extends Object
// jfield PathFindingNodeCostInfoData MAX_TOTAL_COST MAX_NODE_COST
var PathFindingNodeCostInfoData__sinit int64 = 0
var PathFindingNodeCostInfoData__sv_instance int64 = 0
func PathFindingNodeCostInfoData__sget_instance() int64 {
    PathFindingNodeCostInfoData__clinit()
    return PathFindingNodeCostInfoData__sv_instance
    return 0
}
func PathFindingNodeCostInfoData__sset_instance(v int64) int64 {
    PathFindingNodeCostInfoData__clinit()
    PathFindingNodeCostInfoData__sv_instance = v
    return v
    return 0
}
func PathFindingNodeCostInfoData__clinit() int64 {
    if (PathFindingNodeCostInfoData__sinit != 0) {
        return 0
    }
    PathFindingNodeCostInfoData__sinit = 1
    Object__clinit()
    PathFindingNodeCostInfoData__sv_instance = PathFindingNodeCostInfoData__new_0()
    return 0
    return 0
}
func PathFindingNodeCostInfoData__initFields(this int64) int64 {
    PathFindingNodeCostInfoData__uset_MAX_TOTAL_COST(this, Integer__sget_MAX_VALUE())
    if (jexc != 0) {
        return 0
    }
    PathFindingNodeCostInfoData__uset_MAX_NODE_COST(this, jidiv(Integer__sget_MAX_VALUE(), 10000))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PathFindingNodeCostInfoData__s_getInstance_0() int64 {
    PathFindingNodeCostInfoData__clinit()
        return PathFindingNodeCostInfoData__sget_instance()
    return 0
    return 0
}
func PathFindingNodeCostInfoData__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PathFindingNodeCostInfoData__initFields(this)
    return 0
    return 0
}
func PathFindingNodeCostInfoData__new_0() int64 {
    PathFindingNodeCostInfoData__clinit()
    var this int64 = jnew(jcid_PathFindingNodeCostInfoData, jsize_PathFindingNodeCostInfoData)
    _ = this
    PathFindingNodeCostInfoData__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

