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
// jpackage org.allbinary.game.media.graphics.geography.map.racetrack

// jclass BasePathFinderGraphVisitor extends PathFinderGraphVisitorBase
// jfield BasePathFinderGraphVisitor geographicMapInterface edgeMinimum minPathWeight maxPathWeight
var BasePathFinderGraphVisitor__sinit int64 = 0
func BasePathFinderGraphVisitor__clinit() int64 {
    if (BasePathFinderGraphVisitor__sinit != 0) {
        return 0
    }
    BasePathFinderGraphVisitor__sinit = 1
    PathFinderGraphVisitorBase__clinit()
    return 0
    return 0
}
func BasePathFinderGraphVisitor__initFields(this int64) int64 {
    return 0
    return 0
}
func BasePathFinderGraphVisitor__init_4(this int64, p_geographicMapInterface int64, p_edgeMinimum int64, p_minPathWeight int64, p_maxPathWeight int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_edgeMinimum int64 = p_edgeMinimum
    _ = l_edgeMinimum
    var l_minPathWeight int64 = p_minPathWeight
    _ = l_minPathWeight
    var l_maxPathWeight int64 = p_maxPathWeight
    _ = l_maxPathWeight
    PathFinderGraphVisitorBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasePathFinderGraphVisitor__initFields(this)
        BasePathFinderGraphVisitor__uset_geographicMapInterface(this, l_geographicMapInterface)
        BasePathFinderGraphVisitor__uset_edgeMinimum(this, l_edgeMinimum)
        BasePathFinderGraphVisitor__uset_minPathWeight(this, l_minPathWeight)
        BasePathFinderGraphVisitor__uset_maxPathWeight(this, l_maxPathWeight)
    return 0
    return 0
}
func BasePathFinderGraphVisitor__new_4(p_geographicMapInterface int64, p_edgeMinimum int64, p_minPathWeight int64, p_maxPathWeight int64) int64 {
    BasePathFinderGraphVisitor__clinit()
    var this int64 = jnew(jcid_BasePathFinderGraphVisitor, jsize_BasePathFinderGraphVisitor)
    _ = this
    BasePathFinderGraphVisitor__init_4(this, p_geographicMapInterface, p_edgeMinimum, p_minPathWeight, p_maxPathWeight)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasePathFinderGraphVisitor__m_visit_3__pOOO(this int64, p_graph int64, p_startPathFindingNodeList int64, p_endPathFindingNodeList int64) int64 {
    var l_graph int64 = p_graph
    _ = l_graph
    var l_startPathFindingNodeList int64 = p_startPathFindingNodeList
    _ = l_startPathFindingNodeList
    var l_endPathFindingNodeList int64 = p_endPathFindingNodeList
    _ = l_endPathFindingNodeList
    return 0
    return 0
}
func BasePathFinderGraphVisitor__m_fixPath_3__pOOO(this int64, p_startPathFindingNodeList int64, p_endPathFindingNodeList int64, p_pathList int64) int64 {
    var l_startPathFindingNodeList int64 = p_startPathFindingNodeList
    _ = l_startPathFindingNodeList
    var l_endPathFindingNodeList int64 = p_endPathFindingNodeList
    _ = l_endPathFindingNodeList
    var l_pathList int64 = p_pathList
    _ = l_pathList
        var l_startPathFindingNode int64 = 0
        _ = l_startPathFindingNode
        {
            var l_index int64 = ji(jm_size_0(l_startPathFindingNodeList) - 1)
        _ = l_index
            var jfirst_N68980 bool = true
_ = jfirst_N68980
            for {
                if (!jfirst_N68980) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N68980 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_startPathFindingNode = jm_get_1__hI(l_startPathFindingNodeList, l_index)
            if (jexc != 0) {
    break
    }
            jm_remove_1__hU(l_pathList, jgetf_geographicMapCellPosition(l_startPathFindingNode))
            if (jexc != 0) {
    break
    }
            jm_addAt_2__hIU(l_pathList, 0, jgetf_geographicMapCellPosition(l_startPathFindingNode))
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
func BasePathFinderGraphVisitor__m_isValid_1__pO(this int64, p_graphPath int64) int64 {
    var l_graphPath int64 = p_graphPath
    _ = l_graphPath
        return 0
    return 0
    return 0
}
func BasePathFinderGraphVisitor__m_getInvalidReason_1__pO(this int64, p_graphPath int64) int64 {
    var l_graphPath int64 = p_graphPath
    _ = l_graphPath
        return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
    return 0
    return 0
}

