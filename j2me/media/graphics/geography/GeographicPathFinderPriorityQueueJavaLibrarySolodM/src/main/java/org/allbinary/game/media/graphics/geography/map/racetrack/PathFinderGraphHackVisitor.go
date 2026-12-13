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

// jclass PathFinderGraphHackVisitor extends BasePathFinderGraphVisitor
var PathFinderGraphHackVisitor__sinit int64 = 0
func PathFinderGraphHackVisitor__clinit() int64 {
    if (PathFinderGraphHackVisitor__sinit != 0) {
        return 0
    }
    PathFinderGraphHackVisitor__sinit = 1
    BasePathFinderGraphVisitor__clinit()
    return 0
    return 0
}
func PathFinderGraphHackVisitor__initFields(this int64) int64 {
    return 0
    return 0
}
func PathFinderGraphHackVisitor__init_4(this int64, p_geographicMapInterface int64, p_edgeMinimum int64, p_minPathWeight int64, p_maxPathWeight int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_edgeMinimum int64 = p_edgeMinimum
    _ = l_edgeMinimum
    var l_minPathWeight int64 = p_minPathWeight
    _ = l_minPathWeight
    var l_maxPathWeight int64 = p_maxPathWeight
    _ = l_maxPathWeight
        BasePathFinderGraphVisitor__init_4(this, l_geographicMapInterface, l_edgeMinimum, l_minPathWeight, l_maxPathWeight)
        if (jexc != 0) {
    return 0
    }
        PathFinderGraphHackVisitor__initFields(this)
    return 0
    return 0
}
func PathFinderGraphHackVisitor__new_4(p_geographicMapInterface int64, p_edgeMinimum int64, p_minPathWeight int64, p_maxPathWeight int64) int64 {
    PathFinderGraphHackVisitor__clinit()
    var this int64 = jnew(jcid_PathFinderGraphHackVisitor, jsize_PathFinderGraphHackVisitor)
    _ = this
    PathFinderGraphHackVisitor__init_4(this, p_geographicMapInterface, p_edgeMinimum, p_minPathWeight, p_maxPathWeight)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PathFinderGraphHackVisitor__m_visit_3__pOOO(this int64, p_graph int64, p_startPathFindingNodeList int64, p_endPathFindingNodeList int64) int64 {
    var l_graph int64 = p_graph
    _ = l_graph
    var l_startPathFindingNodeList int64 = p_startPathFindingNodeList
    _ = l_startPathFindingNodeList
    var l_endPathFindingNodeList int64 = p_endPathFindingNodeList
    _ = l_endPathFindingNodeList
        jm_fixStart_2__hOO__xAny_BasicArrayList(this, l_graph, l_startPathFindingNodeList)
        if (jexc != 0) {
    return 0
    }
        jm_fixEnd_2__hOO__xAny_BasicArrayList(this, l_graph, l_endPathFindingNodeList)
        if (jexc != 0) {
    return 0
    }
        jm_fixOverPassEdges_1__hO__xAny(this, l_graph)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PathFinderGraphHackVisitor__m_fixStart_2__pOO(this int64, p_graph int64, p_startPathFindingNodeList int64) int64 {
    var l_graph int64 = p_graph
    _ = l_graph
    var l_startPathFindingNodeList int64 = p_startPathFindingNodeList
    _ = l_startPathFindingNodeList
    return 0
    return 0
}
func PathFinderGraphHackVisitor__m_fixEnd_2__pOO(this int64, p_graph int64, p_endPathFindingNodeList int64) int64 {
    var l_graph int64 = p_graph
    _ = l_graph
    var l_endPathFindingNodeList int64 = p_endPathFindingNodeList
    _ = l_endPathFindingNodeList
    return 0
    return 0
}
func PathFinderGraphHackVisitor__m_fixOverPassEdges_1__pO(this int64, p_graph int64) int64 {
    var l_graph int64 = p_graph
    _ = l_graph
    return 0
    return 0
}
func PathFinderGraphHackVisitor__m_fixPath_3__pOOO(this int64, p_startPathFindingNodeList int64, p_endPathFindingNodeList int64, p_pathList int64) int64 {
    var l_startPathFindingNodeList int64 = p_startPathFindingNodeList
    _ = l_startPathFindingNodeList
    var l_endPathFindingNodeList int64 = p_endPathFindingNodeList
    _ = l_endPathFindingNodeList
    var l_pathList int64 = p_pathList
    _ = l_pathList
    return 0
    return 0
}
func PathFinderGraphHackVisitor__m_removeOverPassEdges_1__pO(this int64, p_pathList int64) int64 {
    var l_pathList int64 = p_pathList
    _ = l_pathList
    return 0
    return 0
}
func PathFinderGraphHackVisitor__m_isValid_1__pO(this int64, p_graphPath int64) int64 {
    var l_graphPath int64 = p_graphPath
    _ = l_graphPath
        return 0
    return 0
    return 0
}

