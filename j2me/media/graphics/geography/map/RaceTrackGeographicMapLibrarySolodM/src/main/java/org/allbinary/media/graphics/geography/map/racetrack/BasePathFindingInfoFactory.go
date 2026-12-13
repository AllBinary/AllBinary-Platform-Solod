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
// jpackage org.allbinary.media.graphics.geography.map.racetrack

// jclass BasePathFindingInfoFactory extends Object
// jfield BasePathFindingInfoFactory logUtil
var BasePathFindingInfoFactory__sinit int64 = 0
func BasePathFindingInfoFactory__clinit() int64 {
    if (BasePathFindingInfoFactory__sinit != 0) {
        return 0
    }
    BasePathFindingInfoFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BasePathFindingInfoFactory__initFields(this int64) int64 {
    BasePathFindingInfoFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasePathFindingInfoFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BasePathFindingInfoFactory__initFields(this)
    return 0
}
func BasePathFindingInfoFactory__new_0() int64 {
    BasePathFindingInfoFactory__clinit()
    var this int64 = jnew(jcid_BasePathFindingInfoFactory, jsize_BasePathFindingInfoFactory)
    _ = this
    BasePathFindingInfoFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasePathFindingInfoFactory__m_init_3__pOOA(this int64, p_geographicMapInterface int64, p_pathFindingInfo int64, p_mapArray int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_mapArray int64 = p_mapArray
    _ = l_mapArray
        // local class RaceTrackGeographicMapCellPositionFactoryInitVisitor
        jm_visit_1__hO__xRaceTrackGeographicMapCellPositionFactoryInitVisitor(jm_getGeographicMapCellPositionFactory_0(l_geographicMapInterface), RaceTrackGeographicMapCellPositionFactoryInitVisitor__new_4(this, l_geographicMapInterface, l_pathFindingInfo, l_mapArray))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasePathFindingInfoFactory__m_addStartPathFindingNode_2__pOO(this int64, p_pathFindingInfo int64, p_startGeographicMapCellPosition int64) int64 {
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_startGeographicMapCellPosition int64 = p_startGeographicMapCellPosition
    _ = l_startGeographicMapCellPosition
        jm_addStartPathFindingNode_1__hO__xPathFindingNode(l_pathFindingInfo, PathFindingNode__new_2(jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()), l_startGeographicMapCellPosition))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasePathFindingInfoFactory__m_addEndPathFindingNode_2__pOO(this int64, p_pathFindingInfo int64, p_endGeographicMapCellPosition int64) int64 {
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_endGeographicMapCellPosition int64 = p_endGeographicMapCellPosition
    _ = l_endGeographicMapCellPosition
        jm_addEndPathFindingNode_1__hO__xPathFindingNode(l_pathFindingInfo, PathFindingNode__new_2(jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()), l_endGeographicMapCellPosition))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasePathFindingInfoFactory__m_getInstancePathFindingInfo_2__pOA(this int64, p_geographicMapInterface int64, p_graphArray int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_graphArray int64 = p_graphArray
    _ = l_graphArray
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

// jclass RaceTrackGeographicMapCellPositionFactoryInitVisitor extends Object implements GeographicMapCellPositionFactoryInitVisitorInterface
// jfield RaceTrackGeographicMapCellPositionFactoryInitVisitor startLineId finishLineId pathFindingInfoFactory geographicMapInterface pathFindingInfo mapArray
// jouter RaceTrackGeographicMapCellPositionFactoryInitVisitor BasePathFindingInfoFactory
var RaceTrackGeographicMapCellPositionFactoryInitVisitor__sinit int64 = 0
func RaceTrackGeographicMapCellPositionFactoryInitVisitor__clinit() int64 {
    if (RaceTrackGeographicMapCellPositionFactoryInitVisitor__sinit != 0) {
        return 0
    }
    RaceTrackGeographicMapCellPositionFactoryInitVisitor__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func RaceTrackGeographicMapCellPositionFactoryInitVisitor__initFields(this int64) int64 {
    return 0
    return 0
}
func RaceTrackGeographicMapCellPositionFactoryInitVisitor__init_4(this int64, p_pathFindingInfoFactory int64, p_geographicMapInterface int64, p_pathFindingInfo int64, p_mapArray int64) int64 {
    var l_pathFindingInfoFactory int64 = p_pathFindingInfoFactory
    _ = l_pathFindingInfoFactory
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_mapArray int64 = p_mapArray
    _ = l_mapArray
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RaceTrackGeographicMapCellPositionFactoryInitVisitor__initFields(this)
                RaceTrackGeographicMapCellPositionFactoryInitVisitor__uset_pathFindingInfoFactory(this, l_pathFindingInfoFactory)
                RaceTrackGeographicMapCellPositionFactoryInitVisitor__uset_geographicMapInterface(this, l_geographicMapInterface)
                RaceTrackGeographicMapCellPositionFactoryInitVisitor__uset_pathFindingInfo(this, l_pathFindingInfo)
                RaceTrackGeographicMapCellPositionFactoryInitVisitor__uset_mapArray(this, l_mapArray)
                var l_raceTrackGeographicMapCellTypeFactory int64 = jm_getGeographicMapCellTypeFactory_0(l_geographicMapInterface)
                _ = l_raceTrackGeographicMapCellTypeFactory
                if (jexc != 0) {
    return 0
    }
                RaceTrackGeographicMapCellPositionFactoryInitVisitor__uset_startLineId(this, jm_getStartType_0(l_raceTrackGeographicMapCellTypeFactory))
                if (jexc != 0) {
    return 0
    }
                RaceTrackGeographicMapCellPositionFactoryInitVisitor__uset_finishLineId(this, jm_getEndType_0(l_raceTrackGeographicMapCellTypeFactory))
                if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RaceTrackGeographicMapCellPositionFactoryInitVisitor__new_4(p_pathFindingInfoFactory int64, p_geographicMapInterface int64, p_pathFindingInfo int64, p_mapArray int64) int64 {
    RaceTrackGeographicMapCellPositionFactoryInitVisitor__clinit()
    var this int64 = jnew(jcid_RaceTrackGeographicMapCellPositionFactoryInitVisitor, jsize_RaceTrackGeographicMapCellPositionFactoryInitVisitor)
    _ = this
    RaceTrackGeographicMapCellPositionFactoryInitVisitor__init_4(this, p_pathFindingInfoFactory, p_geographicMapInterface, p_pathFindingInfo, p_mapArray)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RaceTrackGeographicMapCellPositionFactoryInitVisitor__m_visit_2__pOO(this int64, p_tiledLayer int64, p_cellPosition int64) int64 {
    var l_tiledLayer int64 = p_tiledLayer
    _ = l_tiledLayer
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
                var l_row int64 = jm_getRow_0(l_cellPosition)
                _ = l_row
                if (jexc != 0) {
    return 0
    }
                var l_column int64 = jm_getColumn_0(l_cellPosition)
                _ = l_column
                if (jexc != 0) {
    return 0
    }
                for {
                    var l_cellTypeId int64 = jr_aget(jr_aget(RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_mapArray(this), l_row), l_column)
                    _ = l_cellTypeId
                    if (jexc != 0) {
    break
    }
                    var l_geographicCellType int64 = jm_getCellTypeFromMapCellTypeInt_1__hI(RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_geographicMapInterface(this), l_cellTypeId)
                    _ = l_geographicCellType
                    if (jexc != 0) {
    break
    }
                    if jt(jb(l_geographicCellType == RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_startLineId(this))) {
                        jm_addStartPathFindingNode_2__hOO(RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_pathFindingInfoFactory(this), RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_pathFindingInfo(this), l_cellPosition)
                        if (jexc != 0) {
    break
    }
                    }
                    if jt(jb(l_geographicCellType == RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_finishLineId(this))) {
                        if jt(jb(l_geographicCellType == RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_startLineId(this))) {
                            jm_addEndPathFindingNode_2__hOU(RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_pathFindingInfoFactory(this), RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_pathFindingInfo(this), jm_getInstance_7__hOIIIIII(jm_getGeographicMapCellPositionFactoryInterface_0(RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_geographicMapInterface(this)), RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_geographicMapInterface(this), jm_getColumn_0(l_cellPosition), jm_getRow_0(l_cellPosition), jm_getColumns_0(l_tiledLayer), jm_getRows_0(l_tiledLayer), jm_getCellWidth_0(l_tiledLayer), jm_getCellHeight_0(l_tiledLayer)))
                            if (jexc != 0) {
    break
    }
                        } else {
                            jm_addEndPathFindingNode_2__hOO(RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_pathFindingInfoFactory(this), RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_pathFindingInfo(this), l_cellPosition)
                            if (jexc != 0) {
    break
    }
                        }
                    }
                    var l_raceTrackGeographicMapCellTypeFactory int64 = jm_getGeographicMapCellTypeFactory_0(RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_geographicMapInterface(this))
                    _ = l_raceTrackGeographicMapCellTypeFactory
                    if (jexc != 0) {
    break
    }
                    var l_geographicMapCellTypeFactory int64 = GeographicMapCellTypeFactory__s_getInstance_0()
                    _ = l_geographicMapCellTypeFactory
                    if (jexc != 0) {
    break
    }
                    if jt(jm_isPath_1__hU(l_raceTrackGeographicMapCellTypeFactory, jm_get_1__hI(l_geographicMapCellTypeFactory, l_geographicCellType))) {
                        jm_track_1__hO__xGeographicMapCellPosition(RaceTrackRoadsGeographicMapCellHistoryFactory__s_getInstance_0(), l_cellPosition)
                        if (jexc != 0) {
    break
    }
                    } else {
                    }
                    break
                }
                if (jexc != 0 && (jr_catch(jcid_Exception))) {
                    var l_e int64 = jexc
_ = l_e
                    jexc = 0
                    var l_commonSeps int64 = CommonSeps__s_getInstance_0()
                    _ = l_commonSeps
                    if (jexc != 0) {
    return 0
    }
                    jm_put_4__hSOSU(jgetf_logUtil(RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_pathFindingInfoFactory(this)), jm_toString_0(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jgetf_BRACKET_OPEN(l_commonSeps)), l_row), jgetf_BRACKET_CLOSE(l_commonSeps)), jgetf_BRACKET_OPEN(l_commonSeps)), l_column), jr_literal(&jls_1aa789cad712, "] in [")), jr_alen(RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_mapArray(this))), jgetf_BRACKET_CLOSE(l_commonSeps)), jgetf_BRACKET_OPEN(l_commonSeps)), jr_alen(jr_aget(RaceTrackGeographicMapCellPositionFactoryInitVisitor__uget_mapArray(this), 0))), jgetf_BRACKET_CLOSE(l_commonSeps))), this, jr_literal(&jls_a03dc981f84f, "visit"), l_e)
                    if (jexc != 0) {
    return 0
    }
                    jthrow(l_e)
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
var jls_1aa789cad712 int64 = 0
var jls_a03dc981f84f int64 = 0

