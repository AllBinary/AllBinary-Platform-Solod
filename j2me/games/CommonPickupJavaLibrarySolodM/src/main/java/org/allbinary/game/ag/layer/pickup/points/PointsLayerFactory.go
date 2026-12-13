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
// jpackage org.allbinary.game.ag.layer.pickup.points

// jclass PointsLayerFactory extends Object implements AllBinaryLayerFactoryInterface
// jfield PointsLayerFactory points
var PointsLayerFactory__sinit int64 = 0
func PointsLayerFactory__clinit() int64 {
    if (PointsLayerFactory__sinit != 0) {
        return 0
    }
    PointsLayerFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func PointsLayerFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func PointsLayerFactory__init_1(this int64, p_points int64) int64 {
    var l_points int64 = p_points
    _ = l_points
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PointsLayerFactory__initFields(this)
        PointsLayerFactory__uset_points(this, l_points)
    return 0
    return 0
}
func PointsLayerFactory__new_1(p_points int64) int64 {
    PointsLayerFactory__clinit()
    var this int64 = jnew(jcid_PointsLayerFactory, jsize_PointsLayerFactory)
    _ = this
    PointsLayerFactory__init_1(this, p_points)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PointsLayerFactory__m_getInstance_0(this int64) int64 {
        return PointsLayer__new_1(PointsLayerFactory__uget_points(this))
    return 0
    return 0
}

