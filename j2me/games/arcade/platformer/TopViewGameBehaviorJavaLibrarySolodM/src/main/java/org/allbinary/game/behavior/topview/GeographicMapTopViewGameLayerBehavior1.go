// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.game.behavior.topview

// jclass GeographicMapTopViewGameLayerBehavior1 extends GeographicMapTopViewLayerBehavior
// jfield GeographicMapTopViewGameLayerBehavior1 logUtil gravityUtil geographicMapBehavior autoStepBlocks offsetY previousGeographicMapCellPosition
var GeographicMapTopViewGameLayerBehavior1__sinit int64 = 0
func GeographicMapTopViewGameLayerBehavior1__clinit() int64 {
    if (GeographicMapTopViewGameLayerBehavior1__sinit != 0) {
        return 0
    }
    GeographicMapTopViewGameLayerBehavior1__sinit = 1
    GeographicMapTopViewLayerBehavior__clinit()
    return 0
    return 0
}
func GeographicMapTopViewGameLayerBehavior1__initFields(this int64) int64 {
    GeographicMapTopViewGameLayerBehavior1__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GeographicMapTopViewGameLayerBehavior1__uset_gravityUtil(this, GravityUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GeographicMapTopViewGameLayerBehavior1__uset_geographicMapBehavior(this, MultiGeographicMapBehavior__new_0())
    if (jexc != 0) {
        return 0
    }
    GeographicMapTopViewGameLayerBehavior1__uset_previousGeographicMapCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GeographicMapTopViewGameLayerBehavior1__init_3(this int64, p_maxGravityActionIndex int64, p_autoStepBlocks int64, p_offsetY int64) int64 {
    var l_maxGravityActionIndex int64 = p_maxGravityActionIndex
    _ = l_maxGravityActionIndex
    var l_autoStepBlocks int64 = p_autoStepBlocks
    _ = l_autoStepBlocks
    var l_offsetY int64 = p_offsetY
    _ = l_offsetY
        GeographicMapTopViewLayerBehavior__init_1(this, l_maxGravityActionIndex)
        if (jexc != 0) {
    return 0
    }
        GeographicMapTopViewGameLayerBehavior1__initFields(this)
        GeographicMapTopViewGameLayerBehavior1__uset_autoStepBlocks(this, l_autoStepBlocks)
        GeographicMapTopViewGameLayerBehavior1__uset_offsetY(this, l_offsetY)
    return 0
    return 0
}
func GeographicMapTopViewGameLayerBehavior1__new_3(p_maxGravityActionIndex int64, p_autoStepBlocks int64, p_offsetY int64) int64 {
    GeographicMapTopViewGameLayerBehavior1__clinit()
    var this int64 = jnew(jcid_GeographicMapTopViewGameLayerBehavior1, jsize_GeographicMapTopViewGameLayerBehavior1)
    _ = this
    GeographicMapTopViewGameLayerBehavior1__init_3(this, p_maxGravityActionIndex, p_autoStepBlocks, p_offsetY)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GeographicMapTopViewGameLayerBehavior1__m_gravity_4__pOAAO(this int64, p_velocityProperties int64, p_geographicMapInterfaceArray int64, p_geographicMapCellTypeArray int64, p_geographicMapCellPosition int64) int64 {
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_geographicMapCellTypeArray int64 = p_geographicMapCellTypeArray
    _ = l_geographicMapCellTypeArray
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        if jt(jb(l_geographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) {
            jm_getCellTypeAt_3__hAAO(GeographicMapTopViewGameLayerBehavior1__uget_geographicMapBehavior(this), l_geographicMapInterfaceArray, l_geographicMapCellTypeArray, l_geographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
            var l_hasSolidBlock int64 = jm_hasSolidBlock_2__hAA(this, l_geographicMapInterfaceArray, l_geographicMapCellTypeArray)
            _ = l_hasSolidBlock
            if (jexc != 0) {
    return 0
    }
            if jt(jnot(l_hasSolidBlock)) {
                jm_process_2__hOI__xVelocityProperties_int(GeographicMapTopViewGameLayerBehavior1__uget_gravityUtil(this), l_velocityProperties, jgetf_GAME_GRAVITY_VELOCITY(GeographicMapTopViewGameLayerBehavior1__uget_gravityUtil(this)))
                if (jexc != 0) {
    return 0
    }
                jm_limitXYToForwardAndReverseMaxVelocity_0(l_velocityProperties)
                if (jexc != 0) {
    return 0
    }
                jm_gravity_0(this)
                if (jexc != 0) {
    return 0
    }
            } else {
            }
        }
    return 0
    return 0
}
func GeographicMapTopViewGameLayerBehavior1__m_getPosition_4__pAOII(this int64, p_geographicMapInterfaceArray int64, p_layer int64, p_x int64, p_y int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_layer int64 = p_layer
    _ = l_layer
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_xCellPosition int64 = ji(ji(jm_getXP_0(l_layer) + ji(0 - l_x)) + jm_getWidth_0(l_layer))
        _ = l_xCellPosition
        if (jexc != 0) {
    return 0
    }
        var l_yCellPosition int64 = ji(ji(jm_getYP_0(l_layer) + ji(0 - l_y)) + jm_getHeight_0(l_layer))
        _ = l_yCellPosition
        if (jexc != 0) {
    return 0
    }
        return jm_getCellPositionAtXYNoThrow_2__hII(jr_aget(l_geographicMapInterfaceArray, 0), l_xCellPosition, l_yCellPosition)
    return 0
    return 0
}
func GeographicMapTopViewGameLayerBehavior1__m_getLeftPosition_2__pAO(this int64, p_geographicMapInterfaceArray int64, p_layer int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_layer int64 = p_layer
    _ = l_layer
        var l_xCellPosition int64 = jm_getXP_0(l_layer)
        _ = l_xCellPosition
        if (jexc != 0) {
    return 0
    }
        var l_yCellPosition int64 = ji(jm_getYP_0(l_layer) + jm_getHeight_0(l_layer))
        _ = l_yCellPosition
        if (jexc != 0) {
    return 0
    }
        return jm_getCellPositionAtXYNoThrow_2__hII(jr_aget(l_geographicMapInterfaceArray, 0), l_xCellPosition, l_yCellPosition)
    return 0
    return 0
}
func GeographicMapTopViewGameLayerBehavior1__m_getRightPosition_2__pAO(this int64, p_geographicMapInterfaceArray int64, p_layer int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_layer int64 = p_layer
    _ = l_layer
        var l_xCellPosition int64 = ji(jm_getXP_0(l_layer) + jm_getWidth_0(l_layer))
        _ = l_xCellPosition
        if (jexc != 0) {
    return 0
    }
        var l_yCellPosition int64 = ji(jm_getYP_0(l_layer) + jm_getHeight_0(l_layer))
        _ = l_yCellPosition
        if (jexc != 0) {
    return 0
    }
        return jm_getCellPositionAtXYNoThrow_2__hII(jr_aget(l_geographicMapInterfaceArray, 0), l_xCellPosition, l_yCellPosition)
    return 0
    return 0
}
func GeographicMapTopViewGameLayerBehavior1__m_getGeographicMapCellPositionIfNotSolidBlockOrOffMapLocation_6__pAAOOII(this int64, p_geographicMapInterfaceArray int64, p_geographicMapCellTypeArray int64, p_velocityProperties int64, p_layer int64, p_x int64, p_y int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_geographicMapCellTypeArray int64 = p_geographicMapCellTypeArray
    _ = l_geographicMapCellTypeArray
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
    var l_layer int64 = p_layer
    _ = l_layer
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_geographicMapCellPosition int64 = jm_getPosition_4__hAOII(this, l_geographicMapInterfaceArray, l_layer, l_x, l_y)
        _ = l_geographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(GeographicMapTopViewGameLayerBehavior1__uget_previousGeographicMapCellPosition(this) != l_geographicMapCellPosition)) && jt(jb(l_geographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())))) {
            var l_possibleStepGeographicMapCellPosition int64 = l_geographicMapCellPosition
            _ = l_possibleStepGeographicMapCellPosition
            var l_tiledLayer int64 = jm_getAllBinaryTiledLayer_0(jr_aget(l_geographicMapInterfaceArray, 0))
            _ = l_tiledLayer
            if (jexc != 0) {
    return 0
    }
            if jt(jb(jt(jb(jt(jb(jt(jb(jm_getColumn_0(l_possibleStepGeographicMapCellPosition) > 0)) && jt(jb(jm_getRow_0(l_possibleStepGeographicMapCellPosition) > 0)))) && jt(jb(jm_getColumn_0(l_possibleStepGeographicMapCellPosition) < jm_getColumns_0(l_tiledLayer))))) && jt(jb(jm_getRow_0(l_possibleStepGeographicMapCellPosition) < jm_getRows_0(l_tiledLayer))))) {
                jm_getCellTypeAt_3__hAAO(GeographicMapTopViewGameLayerBehavior1__uget_geographicMapBehavior(this), l_geographicMapInterfaceArray, l_geographicMapCellTypeArray, l_possibleStepGeographicMapCellPosition)
                if (jexc != 0) {
    return 0
    }
                var l_hasSolidBlock int64 = jm_hasSolidBlock_2__hAA(this, l_geographicMapInterfaceArray, l_geographicMapCellTypeArray)
                _ = l_hasSolidBlock
                if (jexc != 0) {
    return 0
    }
                if jt(l_hasSolidBlock) {
                    jm_setint_1__hI(jm_getVelocityXBasicDecimalP_0(l_velocityProperties), 0)
                    if (jexc != 0) {
    return 0
    }
                    GeographicMapTopViewGameLayerBehavior1__uset_previousGeographicMapCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
                    return SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION()
                } else {
                    GeographicMapTopViewGameLayerBehavior1__uset_previousGeographicMapCellPosition(this, l_possibleStepGeographicMapCellPosition)
                    return l_possibleStepGeographicMapCellPosition
                }
            }
        }
        GeographicMapTopViewGameLayerBehavior1__uset_previousGeographicMapCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
        return SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION()
    return 0
    return 0
}
func GeographicMapTopViewGameLayerBehavior1__m_moveAndLand_7__pAAOOOII(this int64, p_geographicMapInterfaceArray int64, p_geographicMapCellTypeArray int64, p_geographicMapCellPosition int64, p_velocityProperties int64, p_layer int64, p_x int64, p_y int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_geographicMapCellTypeArray int64 = p_geographicMapCellTypeArray
    _ = l_geographicMapCellTypeArray
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
    var l_layer int64 = p_layer
    _ = l_layer
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        if jt(jb(l_geographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) {
            var l_topViewCharacterInterface int64 = (l_layer)
            _ = l_topViewCharacterInterface
            jm_terrainMove_4__hAAII(l_topViewCharacterInterface, l_geographicMapInterfaceArray, l_geographicMapCellTypeArray, l_x, l_y)
            if (jexc != 0) {
    return 0
    }
        } else {
        }
    return 0
    return 0
}
func GeographicMapTopViewGameLayerBehavior1__m_move_6__pAAOOII(this int64, p_geographicMapInterfaceArray int64, p_geographicMapCellTypeArray int64, p_velocityProperties int64, p_layer int64, p_x int64, p_y int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_geographicMapCellTypeArray int64 = p_geographicMapCellTypeArray
    _ = l_geographicMapCellTypeArray
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
    var l_layer int64 = p_layer
    _ = l_layer
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_geographicMapCellPosition int64 = jm_getGeographicMapCellPositionIfNotSolidBlockOrOffMapLocation_6__hAAOOII(this, l_geographicMapInterfaceArray, l_geographicMapCellTypeArray, l_velocityProperties, l_layer, l_x, l_y)
        _ = l_geographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        jm_moveAndLand_7__hAAOOOII(this, l_geographicMapInterfaceArray, l_geographicMapCellTypeArray, l_geographicMapCellPosition, l_velocityProperties, l_layer, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_geographicMapCellPosition == SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) {
            return 0
        } else {
            return 1
        }
    return 0
    return 0
}
func GeographicMapTopViewGameLayerBehavior1__m_left_4__pAAOO(this int64, p_geographicMapInterfaceArray int64, p_geographicMapCellTypeArray int64, p_velocityProperties int64, p_layer int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_geographicMapCellTypeArray int64 = p_geographicMapCellTypeArray
    _ = l_geographicMapCellTypeArray
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
    var l_layer int64 = p_layer
    _ = l_layer
        var l_geographicMapCellPosition int64 = jm_getLeftPosition_2__hAO(this, l_geographicMapInterfaceArray, l_layer)
        _ = l_geographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_geographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) {
            var l_possibleStepGeographicMapCellPosition int64 = jm_getAt_2__hII(jm_getGeographicMapCellPositionFactory_0(jr_aget(l_geographicMapInterfaceArray, 0)), jm_getColumn_0(l_geographicMapCellPosition), ji(jm_getRow_0(l_geographicMapCellPosition) - 1))
            _ = l_possibleStepGeographicMapCellPosition
            if (jexc != 0) {
    return 0
    }
            jm_getCellTypeAt_3__hAAO(GeographicMapTopViewGameLayerBehavior1__uget_geographicMapBehavior(this), l_geographicMapInterfaceArray, l_geographicMapCellTypeArray, l_possibleStepGeographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
            var l_hasSolidBlock int64 = jm_hasSolidBlock_2__hAA(this, l_geographicMapInterfaceArray, l_geographicMapCellTypeArray)
            _ = l_hasSolidBlock
            if (jexc != 0) {
    return 0
    }
            if jt(l_hasSolidBlock) {
                if jt(GeographicMapTopViewGameLayerBehavior1__uget_autoStepBlocks(this)) {
                    var l_topViewCharacterInterface int64 = (l_layer)
                    _ = l_topViewCharacterInterface
                    jm_leftp_0(l_topViewCharacterInterface)
                    if (jexc != 0) {
    return 0
    }
                } else {
                    jm_setint_1__hI(jm_getVelocityXBasicDecimalP_0(l_velocityProperties), 0)
                    if (jexc != 0) {
    return 0
    }
                }
            } else {
                var l_topViewCharacterInterface int64 = (l_layer)
                _ = l_topViewCharacterInterface
                jm_leftp_0(l_topViewCharacterInterface)
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func GeographicMapTopViewGameLayerBehavior1__m_right_4__pAAOO(this int64, p_geographicMapInterfaceArray int64, p_geographicMapCellTypeArray int64, p_velocityProperties int64, p_layer int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_geographicMapCellTypeArray int64 = p_geographicMapCellTypeArray
    _ = l_geographicMapCellTypeArray
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
    var l_layer int64 = p_layer
    _ = l_layer
        var l_geographicMapCellPosition int64 = jm_getRightPosition_2__hAO(this, l_geographicMapInterfaceArray, l_layer)
        _ = l_geographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_geographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) {
            var l_possibleStepGeographicMapCellPosition int64 = jm_getAt_2__hII(jm_getGeographicMapCellPositionFactory_0(jr_aget(l_geographicMapInterfaceArray, 0)), jm_getColumn_0(l_geographicMapCellPosition), ji(jm_getRow_0(l_geographicMapCellPosition) - 1))
            _ = l_possibleStepGeographicMapCellPosition
            if (jexc != 0) {
    return 0
    }
            jm_getCellTypeAt_3__hAAO(GeographicMapTopViewGameLayerBehavior1__uget_geographicMapBehavior(this), l_geographicMapInterfaceArray, l_geographicMapCellTypeArray, l_possibleStepGeographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
            var l_hasSolidBlock int64 = jm_hasSolidBlock_2__hAA(this, l_geographicMapInterfaceArray, l_geographicMapCellTypeArray)
            _ = l_hasSolidBlock
            if (jexc != 0) {
    return 0
    }
            if jt(l_hasSolidBlock) {
                if jt(GeographicMapTopViewGameLayerBehavior1__uget_autoStepBlocks(this)) {
                    var l_topViewCharacterInterface int64 = (l_layer)
                    _ = l_topViewCharacterInterface
                    jm_rightp_0(l_topViewCharacterInterface)
                    if (jexc != 0) {
    return 0
    }
                } else {
                    jm_setint_1__hI(jm_getVelocityXBasicDecimalP_0(l_velocityProperties), 0)
                    if (jexc != 0) {
    return 0
    }
                }
            } else {
                var l_topViewCharacterInterface int64 = (l_layer)
                _ = l_topViewCharacterInterface
                jm_rightp_0(l_topViewCharacterInterface)
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}

