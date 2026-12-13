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
// jpackage org.allbinary.game.layer.unit

// jclass CollidableUnitBehavior extends CollidableRTSBehavior
// jfield CollidableUnitBehavior layerPartialCellPositionsUtil simpleSteeringVisitor
var CollidableUnitBehavior__sinit int64 = 0
func CollidableUnitBehavior__clinit() int64 {
    if (CollidableUnitBehavior__sinit != 0) {
        return 0
    }
    CollidableUnitBehavior__sinit = 1
    CollidableRTSBehavior__clinit()
    return 0
    return 0
}
func CollidableUnitBehavior__initFields(this int64) int64 {
    CollidableUnitBehavior__uset_layerPartialCellPositionsUtil(this, LayerPartialCellPositionsUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    CollidableUnitBehavior__uset_simpleSteeringVisitor(this, SimpleSteeringVisitor__new_1(this))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CollidableUnitBehavior__init_1(this int64, p_collidable int64) int64 {
    var l_collidable int64 = p_collidable
    _ = l_collidable
        CollidableRTSBehavior__init_1(this, l_collidable)
        if (jexc != 0) {
    return 0
    }
        CollidableUnitBehavior__initFields(this)
    return 0
    return 0
}
func CollidableUnitBehavior__new_1(p_collidable int64) int64 {
    CollidableUnitBehavior__clinit()
    var this int64 = jnew(jcid_CollidableUnitBehavior, jsize_CollidableUnitBehavior)
    _ = this
    CollidableUnitBehavior__init_1(this, p_collidable)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CollidableUnitBehavior__m_collideNone_2__pOO(this int64, p_ownerLayer int64, p_collidableInterfaceCompositeInterface int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
        jm_chase_2__hOO__xCollidableCompositeLayer_CollidableCompositeLayer(this, l_ownerLayer, l_collidableInterfaceCompositeInterface)
        if (jexc != 0) {
    return 0
    }
        var l_rtsLayer int64 = l_collidableInterfaceCompositeInterface
        _ = l_rtsLayer
        if jt(jb(jm_getType_0(l_rtsLayer) == UnitLayer__s_getStaticType_0())) {
            jm_collideUnit_2__hOO__xCollidableCompositeLayer_UnitLayer(this, l_ownerLayer, l_rtsLayer)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CollidableUnitBehavior__m_steer_2__pOO(this int64, p_ownerLayer int64, p_collidableInterfaceCompositeInterface int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
        var l_ownerUnitLayer int64 = l_ownerLayer
        _ = l_ownerUnitLayer
        var l_unitLayer int64 = l_collidableInterfaceCompositeInterface
        _ = l_unitLayer
        var l_angleInfo2 int64 = jm_getAngleInfoP_0(jm_getRotationAnimationInterface_0(l_unitLayer))
        _ = l_angleInfo2
        if (jexc != 0) {
    return 0
    }
        var l_angleInfo int64 = jm_getAngleInfoP_0(jm_getRotationAnimationInterface_0(l_ownerUnitLayer))
        _ = l_angleInfo
        if (jexc != 0) {
    return 0
    }
        var l_angle int64 = ji(jm_getAngle_0(l_angleInfo) - jm_getAngle_0(l_angleInfo2))
        _ = l_angle
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(l_angle < 90)) || jt(jb(l_angle > 270)))) {
            return 1
        } else if jt(jb(jt(jb(l_angle >= 90)) || jt(jb(l_angle <= 270)))) {
            jm_add_1__hU(jm_getGameKeyEventList_0(l_ownerUnitLayer), jm_getInstanceForKey_2__hOU(GameKeyEventFactory__s_getInstance_0(), l_ownerUnitLayer, Canvas__sget_RIGHT()))
            if (jexc != 0) {
    return 0
    }
            return 0
        }
        jthrow(Exception__new_1(jr_literal(&jls_679348fd6db8, "Error")))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CollidableUnitBehavior__m_chase_2__pOO(this int64, p_ownerLayer int64, p_collidableInterfaceCompositeInterface int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
        var l_rtsLayer int64 = l_collidableInterfaceCompositeInterface
        _ = l_rtsLayer
        if jt(jb(jm_getType_0(l_rtsLayer) == UnitLayer__s_getStaticType_0())) {
            if jt(jnot(jm_contains_1__hO__xCollidableCompositeLayer(jm_getList_0(CollidableUnitBehavior__uget_simpleSteeringVisitor(this)), l_collidableInterfaceCompositeInterface))) {
                jm_add_1__hO__xCollidableCompositeLayer(jm_getList_0(CollidableUnitBehavior__uget_simpleSteeringVisitor(this)), l_collidableInterfaceCompositeInterface)
                if (jexc != 0) {
    return 0
    }
            }
            var l_ownerUnitLayer int64 = l_ownerLayer
            _ = l_ownerUnitLayer
            var l_list int64 = jm_getSteeringVisitorList_0(jm_getUnitWaypointBehavior_0(l_ownerUnitLayer))
            _ = l_list
            if (jexc != 0) {
    return 0
    }
            if jt(jnot(jm_contains_1__hO(l_list, CollidableUnitBehavior__uget_simpleSteeringVisitor(this)))) {
                jm_add_1__hO(l_list, CollidableUnitBehavior__uget_simpleSteeringVisitor(this))
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func CollidableUnitBehavior__m_collideUnit_2__pOO(this int64, p_ownerLayer int64, p_unitLayer int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_unitLayer int64 = p_unitLayer
    _ = l_unitLayer
        var l_ownerUnitLayer int64 = l_ownerLayer
        _ = l_ownerUnitLayer
        var l_partialPositionList int64 = UnitLayer__s_getPartialpositionlist_0()
        _ = l_partialPositionList
        if (jexc != 0) {
    return 0
    }
        var l_geographicMapCompositeInterface int64 = jgetf_allBinaryGameLayerManagerP(l_ownerUnitLayer)
        _ = l_geographicMapCompositeInterface
        var l_geographicMapInterface int64 = jr_aget(jm_getGeographicMapInterface_0(l_geographicMapCompositeInterface), 0)
        _ = l_geographicMapInterface
        if (jexc != 0) {
    return 0
    }
        var l_basicGeographicMap int64 = l_geographicMapInterface
        _ = l_basicGeographicMap
        var l_dropCellPositionHistory int64 = DropCellPositionHistory__s_getInstance_0()
        _ = l_dropCellPositionHistory
        if (jexc != 0) {
    return 0
    }
        var l_tiledLayerUtil int64 = TiledLayerUtil__s_getInstance_0()
        _ = l_tiledLayerUtil
        if (jexc != 0) {
    return 0
    }
        var l_tiledLayer int64 = jm_getAllBinaryTiledLayer_0(l_basicGeographicMap)
        _ = l_tiledLayer
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(jm_getXP_0(l_ownerLayer) < jm_getXP_0(l_unitLayer))) && jt(jb(jm_getX2_0(l_ownerLayer) > jm_getXP_0(l_unitLayer))))) {
            var l_diff int64 = ji(jm_getWidth_0(l_ownerLayer) + 1)
            _ = l_diff
            if (jexc != 0) {
    return 0
    }
            jm_getAllDXY_5__hOOIIO__xBasicGeographicMap_CollidableCompositeLayer_int_int_BasicArrayList(CollidableUnitBehavior__uget_layerPartialCellPositionsUtil(this), l_basicGeographicMap, l_ownerLayer, ji(0 - l_diff), 0, l_partialPositionList)
            if (jexc != 0) {
    return 0
    }
            if jt(jnot(jm_anyCellPositionWithDrop_1__hO__xBasicArrayList(l_dropCellPositionHistory, l_partialPositionList))) {
                var l_x int64 = ji(jm_getXP_0(l_unitLayer) - l_diff)
                _ = l_x
                if (jexc != 0) {
    return 0
    }
                var l_y int64 = jm_getYP_0(l_ownerLayer)
                _ = l_y
                if (jexc != 0) {
    return 0
    }
                l_x = jm_keepOnMapX_3__hOII__xAllBinaryTiledLayer_int_int(l_tiledLayerUtil, l_tiledLayer, l_x, jm_getWidth_0(l_ownerLayer))
                if (jexc != 0) {
    return 0
    }
                l_y = jm_keepOnMapY_3__hOII__xAllBinaryTiledLayer_int_int(l_tiledLayerUtil, l_tiledLayer, l_y, jm_getHeight_0(l_ownerLayer))
                if (jexc != 0) {
    return 0
    }
                jm_setPosition_3__hIII(l_ownerLayer, l_x, l_y, jm_getZP_0(l_ownerLayer))
                if (jexc != 0) {
    return 0
    }
            }
            jm_getAllDXY_5__hOOIIO__xBasicGeographicMap_UnitLayer_int_int_BasicArrayList(CollidableUnitBehavior__uget_layerPartialCellPositionsUtil(this), l_basicGeographicMap, l_unitLayer, l_diff, 0, l_partialPositionList)
            if (jexc != 0) {
    return 0
    }
            if jt(jnot(jm_anyCellPositionWithDrop_1__hO__xBasicArrayList(l_dropCellPositionHistory, l_partialPositionList))) {
                var l_x int64 = ji(jm_getXP_0(l_unitLayer) + l_diff)
                _ = l_x
                if (jexc != 0) {
    return 0
    }
                var l_y int64 = jm_getYP_0(l_unitLayer)
                _ = l_y
                if (jexc != 0) {
    return 0
    }
                l_x = jm_keepOnMapX_3__hOII__xAllBinaryTiledLayer_int_int(l_tiledLayerUtil, l_tiledLayer, l_x, jm_getWidth_0(l_unitLayer))
                if (jexc != 0) {
    return 0
    }
                l_y = jm_keepOnMapY_3__hOII__xAllBinaryTiledLayer_int_int(l_tiledLayerUtil, l_tiledLayer, l_y, jm_getHeight_0(l_unitLayer))
                if (jexc != 0) {
    return 0
    }
                jm_setPosition_3__hIII(l_unitLayer, l_x, l_y, jm_getZP_0(l_unitLayer))
                if (jexc != 0) {
    return 0
    }
            }
        }
        if jt(jb(jt(jb(jm_getYP_0(l_ownerLayer) < jm_getYP_0(l_unitLayer))) && jt(jb(jm_getY2_0(l_ownerLayer) > jm_getYP_0(l_unitLayer))))) {
            var l_diff int64 = ji(jm_getHeight_0(l_ownerLayer) + 1)
            _ = l_diff
            if (jexc != 0) {
    return 0
    }
            jm_getAllDXY_5__hOOIIO__xBasicGeographicMap_CollidableCompositeLayer_int_int_BasicArrayList(CollidableUnitBehavior__uget_layerPartialCellPositionsUtil(this), l_basicGeographicMap, l_ownerLayer, 0, ji(0 - l_diff), l_partialPositionList)
            if (jexc != 0) {
    return 0
    }
            if jt(jnot(jm_anyCellPositionWithDrop_1__hO__xBasicArrayList(l_dropCellPositionHistory, l_partialPositionList))) {
                var l_x int64 = jm_getXP_0(l_ownerLayer)
                _ = l_x
                if (jexc != 0) {
    return 0
    }
                var l_y int64 = ji(jm_getYP_0(l_unitLayer) - l_diff)
                _ = l_y
                if (jexc != 0) {
    return 0
    }
                l_x = jm_keepOnMapX_3__hOII__xAllBinaryTiledLayer_int_int(l_tiledLayerUtil, l_tiledLayer, l_x, jm_getWidth_0(l_ownerLayer))
                if (jexc != 0) {
    return 0
    }
                l_y = jm_keepOnMapY_3__hOII__xAllBinaryTiledLayer_int_int(l_tiledLayerUtil, l_tiledLayer, l_y, jm_getHeight_0(l_ownerLayer))
                if (jexc != 0) {
    return 0
    }
                jm_setPosition_3__hIII(l_ownerLayer, l_x, l_y, jm_getZP_0(l_ownerLayer))
                if (jexc != 0) {
    return 0
    }
            }
            jm_getAllDXY_5__hOOIIO__xBasicGeographicMap_UnitLayer_int_int_BasicArrayList(CollidableUnitBehavior__uget_layerPartialCellPositionsUtil(this), l_basicGeographicMap, l_unitLayer, 0, l_diff, l_partialPositionList)
            if (jexc != 0) {
    return 0
    }
            if jt(jnot(jm_anyCellPositionWithDrop_1__hO__xBasicArrayList(l_dropCellPositionHistory, l_partialPositionList))) {
                var l_x int64 = jm_getXP_0(l_unitLayer)
                _ = l_x
                if (jexc != 0) {
    return 0
    }
                var l_y int64 = ji(jm_getYP_0(l_unitLayer) + l_diff)
                _ = l_y
                if (jexc != 0) {
    return 0
    }
                l_x = jm_keepOnMapX_3__hOII__xAllBinaryTiledLayer_int_int(l_tiledLayerUtil, l_tiledLayer, l_x, jm_getWidth_0(l_unitLayer))
                if (jexc != 0) {
    return 0
    }
                l_y = jm_keepOnMapY_3__hOII__xAllBinaryTiledLayer_int_int(l_tiledLayerUtil, l_tiledLayer, l_y, jm_getHeight_0(l_unitLayer))
                if (jexc != 0) {
    return 0
    }
                jm_setPosition_3__hIII(l_unitLayer, l_x, l_y, jm_getZP_0(l_unitLayer))
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}

// jclass SimpleSteeringVisitor extends SteeringVisitor
// jfield SimpleSteeringVisitor jouter
// jouter SimpleSteeringVisitor CollidableUnitBehavior
var SimpleSteeringVisitor__sinit int64 = 0
func SimpleSteeringVisitor__clinit() int64 {
    if (SimpleSteeringVisitor__sinit != 0) {
        return 0
    }
    SimpleSteeringVisitor__sinit = 1
    SteeringVisitor__clinit()
    return 0
    return 0
}
func SimpleSteeringVisitor__initFields(this int64) int64 {
    return 0
    return 0
}
func SimpleSteeringVisitor__init_1(this int64, p_jouter int64) int64 {
    SimpleSteeringVisitor__uset_jouter(this, p_jouter)
    SteeringVisitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SimpleSteeringVisitor__initFields(this)
    return 0
}
func SimpleSteeringVisitor__new_1(p_jouter int64) int64 {
    SimpleSteeringVisitor__clinit()
    var this int64 = jnew(jcid_SimpleSteeringVisitor, jsize_SimpleSteeringVisitor)
    _ = this
    SimpleSteeringVisitor__init_1(this, p_jouter)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SimpleSteeringVisitor__m_visit_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
            var l_logUtil int64 = LogUtil__s_getInstance_0()
            _ = l_logUtil
            if (jexc != 0) {
    return 0
    }
            for {
                var l_ownerLayer int64 = l_anyType
                _ = l_ownerLayer
                if jt(jb(jm_size_0(jm_getList_0(this)) > 0)) {
                    var l_allbinaryLayer int64 = jm_get_1__hI(jm_getList_0(this), 0)
                    _ = l_allbinaryLayer
                    if (jexc != 0) {
    break
    }
                    var l_clear int64 = jm_steer_2__hOO__xCollidableCompositeLayer_CollidableCompositeLayer(SimpleSteeringVisitor__uget_jouter(this), l_ownerLayer, l_allbinaryLayer)
                    _ = l_clear
                    if (jexc != 0) {
    break
    }
                    if jt(l_clear) {
                        jm_clear_0(jm_getList_0(this))
                        if (jexc != 0) {
    break
    }
                        return jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
                    }
                    return jgetf_TRUE(BooleanFactory__s_getInstance_0())
                }
                return jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                var l_commonStrings int64 = CommonStrings__s_getInstance_0()
                _ = l_commonStrings
                if (jexc != 0) {
    return 0
    }
                jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_a03dc981f84f, "visit"), l_e)
                if (jexc != 0) {
    return 0
    }
                return jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
            }
            if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_679348fd6db8 int64 = 0
var jls_a03dc981f84f int64 = 0

