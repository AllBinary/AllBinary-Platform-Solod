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
// jpackage org.allbinary.media.graphics.geography.map.racetrack.drop

// jclass RaceTrackRandomDropCellPositionGenerator extends RaceTrackDropCellPositionGenerator
// jfield RaceTrackRandomDropCellPositionGenerator myRandomFactory cellsPerRowOrColumn totalCells rowArray columnArray cellWidth cellHeight
var RaceTrackRandomDropCellPositionGenerator__sinit int64 = 0
var RaceTrackRandomDropCellPositionGenerator__sv_SINGLETON int64 = 0
func RaceTrackRandomDropCellPositionGenerator__sget_SINGLETON() int64 {
    RaceTrackRandomDropCellPositionGenerator__clinit()
    return RaceTrackRandomDropCellPositionGenerator__sv_SINGLETON
    return 0
}
func RaceTrackRandomDropCellPositionGenerator__sset_SINGLETON(v int64) int64 {
    RaceTrackRandomDropCellPositionGenerator__clinit()
    RaceTrackRandomDropCellPositionGenerator__sv_SINGLETON = v
    return v
    return 0
}
func RaceTrackRandomDropCellPositionGenerator__clinit() int64 {
    if (RaceTrackRandomDropCellPositionGenerator__sinit != 0) {
        return 0
    }
    RaceTrackRandomDropCellPositionGenerator__sinit = 1
    RaceTrackDropCellPositionGenerator__clinit()
    RaceTrackRandomDropCellPositionGenerator__sv_SINGLETON = RaceTrackRandomDropCellPositionGenerator__new_0()
    return 0
    return 0
}
func RaceTrackRandomDropCellPositionGenerator__initFields(this int64) int64 {
    RaceTrackRandomDropCellPositionGenerator__uset_myRandomFactory(this, MyRandomFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RaceTrackRandomDropCellPositionGenerator__uset_cellsPerRowOrColumn(this, 3)
    if (jexc != 0) {
        return 0
    }
    RaceTrackRandomDropCellPositionGenerator__uset_totalCells(this, ji(RaceTrackRandomDropCellPositionGenerator__uget_cellsPerRowOrColumn(this) * RaceTrackRandomDropCellPositionGenerator__uget_cellsPerRowOrColumn(this)))
    if (jexc != 0) {
        return 0
    }
    RaceTrackRandomDropCellPositionGenerator__uset_rowArray(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(9), 0, 0), 1, 1), 2, 2), 3, 0), 4, 1), 5, 2), 6, 0), 7, 1), 8, 2))
    if (jexc != 0) {
        return 0
    }
    RaceTrackRandomDropCellPositionGenerator__uset_columnArray(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(9), 0, 0), 1, 0), 2, 0), 3, 1), 4, 1), 5, 1), 6, 2), 7, 2), 8, 2))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RaceTrackRandomDropCellPositionGenerator__s_getInstance_0() int64 {
    RaceTrackRandomDropCellPositionGenerator__clinit()
        return RaceTrackRandomDropCellPositionGenerator__sget_SINGLETON()
    return 0
    return 0
}
func RaceTrackRandomDropCellPositionGenerator__init_0(this int64) int64 {
    RaceTrackDropCellPositionGenerator__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RaceTrackRandomDropCellPositionGenerator__initFields(this)
    return 0
    return 0
}
func RaceTrackRandomDropCellPositionGenerator__new_0() int64 {
    RaceTrackRandomDropCellPositionGenerator__clinit()
    var this int64 = jnew(jcid_RaceTrackRandomDropCellPositionGenerator, jsize_RaceTrackRandomDropCellPositionGenerator)
    _ = this
    RaceTrackRandomDropCellPositionGenerator__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RaceTrackRandomDropCellPositionGenerator__m_update_2__pOO(this int64, p_allBinaryGameLayerManager int64, p_geographicMapInterface int64) int64 {
    var l_allBinaryGameLayerManager int64 = p_allBinaryGameLayerManager
    _ = l_allBinaryGameLayerManager
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
        RaceTrackDropCellPositionGenerator__m_update_2__hOO__xAllBinaryGameLayerManager_BasicGeographicMap(this, l_allBinaryGameLayerManager, l_geographicMapInterface)
        if (jexc != 0) {
    return 0
    }
        var l_tiledLayer int64 = jm_getAllBinaryTiledLayer_0(l_geographicMapInterface)
        _ = l_tiledLayer
        if (jexc != 0) {
    return 0
    }
        RaceTrackRandomDropCellPositionGenerator__uset_cellWidth(this, jidiv(jm_getCellWidth_0(l_tiledLayer), RaceTrackRandomDropCellPositionGenerator__uget_cellsPerRowOrColumn(this)))
        if (jexc != 0) {
    return 0
    }
        RaceTrackRandomDropCellPositionGenerator__uset_cellHeight(this, jidiv(jm_getCellHeight_0(l_tiledLayer), RaceTrackRandomDropCellPositionGenerator__uget_cellsPerRowOrColumn(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RaceTrackRandomDropCellPositionGenerator__m_drop_2__pOI(this int64, p_allBinaryLayerManager int64, p_index int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
    var l_index int64 = p_index
    _ = l_index
        var l_geographicMapCellPosition int64 = jm_get_1__hI(RaceTrackRandomDropCellPositionGenerator__uget_list(this), l_index)
        _ = l_geographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        var l_point int64 = jm_getPoint_0(l_geographicMapCellPosition)
        _ = l_point
        if (jexc != 0) {
    return 0
    }
        var l_randomCell int64 = jm_getAbsoluteNextInt_1__hI(RaceTrackRandomDropCellPositionGenerator__uget_myRandomFactory(this), RaceTrackRandomDropCellPositionGenerator__uget_totalCells(this))
        _ = l_randomCell
        if (jexc != 0) {
    return 0
    }
        var l_row int64 = jr_aget(RaceTrackRandomDropCellPositionGenerator__uget_rowArray(this), l_randomCell)
        _ = l_row
        if (jexc != 0) {
    return 0
    }
        var l_column int64 = jr_aget(RaceTrackRandomDropCellPositionGenerator__uget_columnArray(this), l_randomCell)
        _ = l_column
        if (jexc != 0) {
    return 0
    }
        var l_x int64 = ji(jm_getX_0(l_point) + (ji(l_row * RaceTrackRandomDropCellPositionGenerator__uget_cellWidth(this))))
        _ = l_x
        if (jexc != 0) {
    return 0
    }
        var l_y int64 = ji(jm_getY_0(l_point) + (ji(l_column * RaceTrackRandomDropCellPositionGenerator__uget_cellHeight(this))))
        _ = l_y
        if (jexc != 0) {
    return 0
    }
        var l_pickedUpLayerInterfaceFactory int64 = jm_getRandomInstance_0(DropLayerFactory__s_getInstance_0())
        _ = l_pickedUpLayerInterfaceFactory
        if (jexc != 0) {
    return 0
    }
        var l_tiledLayer int64 = jm_getAllBinaryTiledLayer_0(RaceTrackRandomDropCellPositionGenerator__uget_raceTrackGeographicMap(this))
        _ = l_tiledLayer
        if (jexc != 0) {
    return 0
    }
        var l_pickupLayer int64 = jm_getInstanceXYZ_4__hOIII__xPickedUpLayerInterfaceFactoryInterface_int_int_int(PickupLayerCircularStaticPool__s_getInstance_0(), l_pickedUpLayerInterfaceFactory, l_x, l_y, ji(jm_getZP_0(l_tiledLayer) + 3))
        _ = l_pickupLayer
        if (jexc != 0) {
    return 0
    }
        jm_setTiledLayer_1__hO__xAllBinaryTiledLayer(l_pickupLayer, l_tiledLayer)
        if (jexc != 0) {
    return 0
    }
        jm_append_1(l_allBinaryLayerManager, jr_strOf(l_pickupLayer))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

