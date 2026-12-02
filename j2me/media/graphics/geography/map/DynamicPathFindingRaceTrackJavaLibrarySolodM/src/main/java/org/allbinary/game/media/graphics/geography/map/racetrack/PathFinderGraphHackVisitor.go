//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.game.media.graphics.geography.map.racetrack
// jclass PathFinderGraphHackVisitor extends BasePathFinderGraphVisitor
// jfield PathFinderGraphHackVisitor logUtil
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
	PathFinderGraphHackVisitor__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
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
	jm_fixStart_2__hOO(this, l_graph, l_startPathFindingNodeList)
	if (jexc != 0) {
		return 0
	}
	jm_fixEnd_2__hOO(this, l_graph, l_endPathFindingNodeList)
	if (jexc != 0) {
		return 0
	}
	jm_fixOverPassEdges_1__hO(this, l_graph)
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
	var l_geographicMapCellPositionFactory int64 = jm_getGeographicMapCellPositionFactory_0(PathFinderGraphHackVisitor__uget_geographicMapInterface(this))
	_ = l_geographicMapCellPositionFactory
	if (jexc != 0) {
		return 0
	}
	var l_tiledLayer int64 = jm_getAllBinaryTiledLayer_0(PathFinderGraphHackVisitor__uget_geographicMapInterface(this))
	_ = l_tiledLayer
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = ji((jm_size_0(l_startPathFindingNodeList) - 1))
		_ = l_index
		var jfirst_N71733 bool = true
		_ = jfirst_N71733
		for {
			if (!jfirst_N71733) {
				l_index = ji((l_index - 1))
			}
			jfirst_N71733 = false
			if (!jt(jb((l_index >= 0)))) {
				break
			}
			var l_startPathFindingNode int64 = jm_get_1__hI(l_startPathFindingNodeList, l_index)
			_ = l_startPathFindingNode
			if (jexc != 0) {
				break
			}
			var l_geographicMapCellPosition int64 = jgetf_geographicMapCellPosition(l_startPathFindingNode)
			_ = l_geographicMapCellPosition
			var l_column int64 = jm_getColumn_0(l_geographicMapCellPosition)
			_ = l_column
			if (jexc != 0) {
				break
			}
			var l_row int64 = jm_getRow_0(l_geographicMapCellPosition)
			_ = l_row
			if (jexc != 0) {
				break
			}
			var l_nextRow int64 = ji((l_row + 1))
			_ = l_nextRow
			if jt(jm_isOnTileLayer_2__hII(l_tiledLayer, l_column, l_nextRow)) {
				var l_geographicMapCellPositionNeighbor int64 = jm_getAt_2__hII(l_geographicMapCellPositionFactory, l_column, l_nextRow)
				_ = l_geographicMapCellPositionNeighbor
				if (jexc != 0) {
					break
				}
				jm_removeEdge_2__hOO(l_graph, l_geographicMapCellPosition, l_geographicMapCellPositionNeighbor)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PathFinderGraphHackVisitor__m_fixEnd_2__pOO(this int64, p_graph int64, p_endPathFindingNodeList int64) int64 {
	var l_graph int64 = p_graph
	_ = l_graph
	var l_endPathFindingNodeList int64 = p_endPathFindingNodeList
	_ = l_endPathFindingNodeList
	var l_geographicMapCellPositionFactory int64 = jm_getGeographicMapCellPositionFactory_0(PathFinderGraphHackVisitor__uget_geographicMapInterface(this))
	_ = l_geographicMapCellPositionFactory
	if (jexc != 0) {
		return 0
	}
	var l_tiledLayer int64 = jm_getAllBinaryTiledLayer_0(PathFinderGraphHackVisitor__uget_geographicMapInterface(this))
	_ = l_tiledLayer
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = ji((jm_size_0(l_endPathFindingNodeList) - 1))
		_ = l_index
		var jfirst_N72390 bool = true
		_ = jfirst_N72390
		for {
			if (!jfirst_N72390) {
				l_index = ji((l_index - 1))
			}
			jfirst_N72390 = false
			if (!jt(jb((l_index >= 0)))) {
				break
			}
			var l_endPathFindingNode int64 = jm_get_1__hI(l_endPathFindingNodeList, l_index)
			_ = l_endPathFindingNode
			if (jexc != 0) {
				break
			}
			var l_geographicMapCellPosition int64 = jgetf_geographicMapCellPosition(l_endPathFindingNode)
			_ = l_geographicMapCellPosition
			jm_addVertex_1__hO(l_graph, l_geographicMapCellPosition)
			if (jexc != 0) {
				break
			}
			var l_column int64 = jm_getColumn_0(l_geographicMapCellPosition)
			_ = l_column
			if (jexc != 0) {
				break
			}
			var l_row int64 = jm_getRow_0(l_geographicMapCellPosition)
			_ = l_row
			if (jexc != 0) {
				break
			}
			var l_nextRow int64 = ji((l_row + 1))
			_ = l_nextRow
			if jt(jm_isOnTileLayer_2__hII(l_tiledLayer, l_column, l_nextRow)) {
				var l_geographicMapCellPositionNeighbor int64 = jm_getAt_2__hII(l_geographicMapCellPositionFactory, l_column, l_nextRow)
				_ = l_geographicMapCellPositionNeighbor
				if (jexc != 0) {
					break
				}
				jm_addEdge_2__hOO(l_graph, l_geographicMapCellPosition, l_geographicMapCellPositionNeighbor)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PathFinderGraphHackVisitor__m_fixOverPassEdges_1__pO(this int64, p_graph int64) int64 {
	var l_graph int64 = p_graph
	_ = l_graph
	var l_geographicMapCellPositionFactory int64 = jm_getGeographicMapCellPositionFactory_0(PathFinderGraphHackVisitor__uget_geographicMapInterface(this))
	_ = l_geographicMapCellPositionFactory
	if (jexc != 0) {
		return 0
	}
	var l_raceTrackGeographicMap int64 = PathFinderGraphHackVisitor__uget_geographicMapInterface(this)
	_ = l_raceTrackGeographicMap
	var l_CellPositionArray int64 = jm_getOverPassGeographicMapCellPositionArray_0(jm_getRaceTrackData_0(l_raceTrackGeographicMap))
	_ = l_CellPositionArray
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = ji((jr_alen(l_CellPositionArray) - 1))
		_ = l_index
		var jfirst_N73138 bool = true
		_ = jfirst_N73138
		for {
			if (!jfirst_N73138) {
				l_index = ji((l_index - 1))
			}
			jfirst_N73138 = false
			if (!jt(jb((l_index >= 0)))) {
				break
			}
			var l_overPassGeographicMapCellPosition int64 = jr_aget(l_CellPositionArray, l_index)
			_ = l_overPassGeographicMapCellPosition
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(PathFinderGraphHackVisitor__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_89e59d971435, "Fixing Over Pass: "), jr_strOfLong(jm_getColumn_0(l_overPassGeographicMapCellPosition))), jr_literal(&jls_50ad1c011bfe, ", ")), jr_strOfLong(jm_getRow_0(l_overPassGeographicMapCellPosition))), this, jr_literal(&jls_7473cebf565b, "fixOverPassEdges"))
			if (jexc != 0) {
				break
			}
			var l_underPassGeographicMapCellPosition int64 = jm_getAt_2__hII(l_geographicMapCellPositionFactory, jm_getColumn_0(l_overPassGeographicMapCellPosition), jm_getRow_0(l_overPassGeographicMapCellPosition))
			_ = l_underPassGeographicMapCellPosition
			if (jexc != 0) {
				break
			}
			var l_rightUnderPassGeographicMapCellPosition int64 = jm_getAt_2__hII(l_geographicMapCellPositionFactory, ji((jm_getColumn_0(l_overPassGeographicMapCellPosition) + 1)), jm_getRow_0(l_overPassGeographicMapCellPosition))
			_ = l_rightUnderPassGeographicMapCellPosition
			if (jexc != 0) {
				break
			}
			var l_leftUnderPassGeographicMapCellPosition int64 = jm_getAt_2__hII(l_geographicMapCellPositionFactory, ji((jm_getColumn_0(l_overPassGeographicMapCellPosition) - 1)), jm_getRow_0(l_overPassGeographicMapCellPosition))
			_ = l_leftUnderPassGeographicMapCellPosition
			if (jexc != 0) {
				break
			}
			jm_removeEdge_2__hOO(l_graph, l_underPassGeographicMapCellPosition, l_rightUnderPassGeographicMapCellPosition)
			if (jexc != 0) {
				break
			}
			jm_removeEdge_2__hOO(l_graph, l_underPassGeographicMapCellPosition, l_leftUnderPassGeographicMapCellPosition)
			if (jexc != 0) {
				break
			}
			jm_addVertex_1__hO(l_graph, l_overPassGeographicMapCellPosition)
			if (jexc != 0) {
				break
			}
			jm_addEdge_2__hOO(l_graph, l_overPassGeographicMapCellPosition, l_rightUnderPassGeographicMapCellPosition)
			if (jexc != 0) {
				break
			}
			jm_addEdge_2__hOO(l_graph, l_overPassGeographicMapCellPosition, l_leftUnderPassGeographicMapCellPosition)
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
func PathFinderGraphHackVisitor__m_fixPath_3__pOOO(this int64, p_startPathFindingNodeList int64, p_endPathFindingNodeList int64, p_pathList int64) int64 {
	var l_startPathFindingNodeList int64 = p_startPathFindingNodeList
	_ = l_startPathFindingNodeList
	var l_endPathFindingNodeList int64 = p_endPathFindingNodeList
	_ = l_endPathFindingNodeList
	var l_pathList int64 = p_pathList
	_ = l_pathList
	{
		var l_index int64 = ji((jm_size_0(l_startPathFindingNodeList) - 1))
		_ = l_index
		var jfirst_N73882 bool = true
		_ = jfirst_N73882
		for {
			if (!jfirst_N73882) {
				l_index = ji((l_index - 1))
			}
			jfirst_N73882 = false
			if (!jt(jb((l_index >= 0)))) {
				break
			}
			var l_endPathFindingNode int64 = jm_get_1__hI(l_endPathFindingNodeList, l_index)
			_ = l_endPathFindingNode
			if (jexc != 0) {
				break
			}
			var l_startPathFindingNode int64 = jm_get_1__hI(l_startPathFindingNodeList, l_index)
			_ = l_startPathFindingNode
			if (jexc != 0) {
				break
			}
			if jt(jm_isSameCellPosition_2__hUU(BasicGeographicMapUtil__s_getInstance_0(), jgetf_geographicMapCellPosition(l_startPathFindingNode), jgetf_geographicMapCellPosition(l_endPathFindingNode))) {
				if jt(jm_remove_1__hU(l_pathList, jgetf_geographicMapCellPosition(l_endPathFindingNode))) {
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
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_removeOverPassEdges_1__hO(this, l_pathList)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PathFinderGraphHackVisitor__m_removeOverPassEdges_1__pO(this int64, p_pathList int64) int64 {
	var l_pathList int64 = p_pathList
	_ = l_pathList
	var l_geographicMapCellPositionFactory int64 = jm_getGeographicMapCellPositionFactory_0(PathFinderGraphHackVisitor__uget_geographicMapInterface(this))
	_ = l_geographicMapCellPositionFactory
	if (jexc != 0) {
		return 0
	}
	var l_raceTrackGeographicMap int64 = PathFinderGraphHackVisitor__uget_geographicMapInterface(this)
	_ = l_raceTrackGeographicMap
	var l_CellPositionArray int64 = jm_getOverPassGeographicMapCellPositionArray_0(jm_getRaceTrackData_0(l_raceTrackGeographicMap))
	_ = l_CellPositionArray
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = ji((jr_alen(l_CellPositionArray) - 1))
		_ = l_index
		var jfirst_N74583 bool = true
		_ = jfirst_N74583
		for {
			if (!jfirst_N74583) {
				l_index = ji((l_index - 1))
			}
			jfirst_N74583 = false
			if (!jt(jb((l_index >= 0)))) {
				break
			}
			var l_overPassGeographicMapCellPosition int64 = jr_aget(l_CellPositionArray, l_index)
			_ = l_overPassGeographicMapCellPosition
			if (jexc != 0) {
				break
			}
			var l_underPassGeographicMapCellPosition int64 = jm_getAt_2__hII(l_geographicMapCellPositionFactory, jm_getColumn_0(l_overPassGeographicMapCellPosition), jm_getRow_0(l_overPassGeographicMapCellPosition))
			_ = l_underPassGeographicMapCellPosition
			if (jexc != 0) {
				break
			}
			var l_indexOf int64 = jm_indexOf_1__hO(l_pathList, l_overPassGeographicMapCellPosition)
			_ = l_indexOf
			if (jexc != 0) {
				break
			}
			if jt(jb((l_indexOf != ((-1))))) {
				jm_set_2__hIO(l_pathList, l_indexOf, l_underPassGeographicMapCellPosition)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PathFinderGraphHackVisitor__m_isValid_1__pO(this int64, p_graphPath int64) int64 {
	var l_graphPath int64 = p_graphPath
	_ = l_graphPath
	if jt(jb((jt(jb((jt(jb((jm_size_0(jm_getEdgeList_0(l_graphPath)) > PathFinderGraphHackVisitor__uget_edgeMinimum(this)))) && jt(jb((jm_getWeight_0(l_graphPath) < PathFinderGraphHackVisitor__uget_maxPathWeight(this))))))) && jt(jb((jm_getWeight_0(l_graphPath) > PathFinderGraphHackVisitor__uget_minPathWeight(this))))))) {
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
var jls_89e59d971435 int64 = 0
var jls_50ad1c011bfe int64 = 0
var jls_7473cebf565b int64 = 0

