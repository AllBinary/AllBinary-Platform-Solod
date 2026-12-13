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
// jpackage org.allbinary.media.graphics.geography.map.drop

// jclass AnyRandomDropCellPositionGenerator extends BaseDropCellPositionGenerator
// jfield AnyRandomDropCellPositionGenerator list geographicMapInterface
var AnyRandomDropCellPositionGenerator__sinit int64 = 0
func AnyRandomDropCellPositionGenerator__clinit() int64 {
    if (AnyRandomDropCellPositionGenerator__sinit != 0) {
        return 0
    }
    AnyRandomDropCellPositionGenerator__sinit = 1
    BaseDropCellPositionGenerator__clinit()
    return 0
    return 0
}
func AnyRandomDropCellPositionGenerator__initFields(this int64) int64 {
    AnyRandomDropCellPositionGenerator__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    AnyRandomDropCellPositionGenerator__uset_geographicMapInterface(this, jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AnyRandomDropCellPositionGenerator__init_0(this int64) int64 {
    BaseDropCellPositionGenerator__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AnyRandomDropCellPositionGenerator__initFields(this)
    return 0
}
func AnyRandomDropCellPositionGenerator__new_0() int64 {
    AnyRandomDropCellPositionGenerator__clinit()
    var this int64 = jnew(jcid_AnyRandomDropCellPositionGenerator, jsize_AnyRandomDropCellPositionGenerator)
    _ = this
    AnyRandomDropCellPositionGenerator__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AnyRandomDropCellPositionGenerator__m_update_2__pOO(this int64, p_allBinaryGameLayerManager int64, p_geographicMapInterface int64) int64 {
    var l_allBinaryGameLayerManager int64 = p_allBinaryGameLayerManager
    _ = l_allBinaryGameLayerManager
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
        AnyRandomDropCellPositionGenerator__uset_geographicMapInterface(this, l_geographicMapInterface)
        var l_basicGeographicMapCellPositionFactory int64 = jm_getGeographicMapCellPositionFactory_0(l_geographicMapInterface)
        _ = l_basicGeographicMapCellPositionFactory
        if (jexc != 0) {
    return 0
    }
        var l_randomFactory int64 = MyRandomFactory__s_getInstance_0()
        _ = l_randomFactory
        if (jexc != 0) {
    return 0
    }
        var l_tiledLayer int64 = jm_getAllBinaryTiledLayer_0(l_geographicMapInterface)
        _ = l_tiledLayer
        if (jexc != 0) {
    return 0
    }
        var l_total int64 = ji(jm_getColumns_0(l_tiledLayer) * jm_getRows_0(l_tiledLayer))
        _ = l_total
        if (jexc != 0) {
    return 0
    }
        var l_randomColumn int64 = 0
        _ = l_randomColumn
        var l_randomRow int64 = 0
        _ = l_randomRow
        var l_geographicMapCellPosition int64 = 0
        _ = l_geographicMapCellPosition
        {
            var l_index int64 = l_total
        _ = l_index
            var jfirst_N71238 bool = true
_ = jfirst_N71238
            for {
                jfirst_N71238 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            l_randomColumn = jm_getAbsoluteNextInt_1__hI(l_randomFactory, jm_getColumns_0(l_tiledLayer))
            if (jexc != 0) {
    break
    }
            l_randomRow = jm_getAbsoluteNextInt_1__hI(l_randomFactory, jm_getRows_0(l_tiledLayer))
            if (jexc != 0) {
    break
    }
            l_geographicMapCellPosition = jm_getAt_2__hII(l_basicGeographicMapCellPositionFactory, l_randomColumn, l_randomRow)
            if (jexc != 0) {
    break
    }
            if jt(jm_isDropAllowedAt_1__hO__xGeographicMapCellPosition(this, l_geographicMapCellPosition)) {
                jm_add_1__hO__xGeographicMapCellPosition(AnyRandomDropCellPositionGenerator__uget_list(this), l_geographicMapCellPosition)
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
func AnyRandomDropCellPositionGenerator__m_processTick_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
    return 0
    return 0
}

