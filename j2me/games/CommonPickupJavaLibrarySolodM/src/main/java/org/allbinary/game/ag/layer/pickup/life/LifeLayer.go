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
// jpackage org.allbinary.game.ag.layer.pickup.life

// jclass LifeLayer extends AllBinaryLayer implements LifeVisitorInterface
var LifeLayer__sinit int64 = 0
func LifeLayer__clinit() int64 {
    if (LifeLayer__sinit != 0) {
        return 0
    }
    LifeLayer__sinit = 1
    AllBinaryLayer__clinit()
    return 0
    return 0
}
func LifeLayer__initFields(this int64) int64 {
    return 0
    return 0
}
func LifeLayer__init_0(this int64) int64 {
        AllBinaryLayer__init_3(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Rectangle__new_3(jgetf_ZERO_ZERO(PointFactory__s_getInstance_0()), 0, 0), ViewPosition__s_getInstanceD_0())
        if (jexc != 0) {
    return 0
    }
        LifeLayer__initFields(this)
    return 0
    return 0
}
func LifeLayer__new_0() int64 {
    LifeLayer__clinit()
    var this int64 = jnew(jcid_LifeLayer, jsize_LifeLayer)
    _ = this
    LifeLayer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LifeLayer__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    return 0
    return 0
}
func LifeLayer__m_visit_1__pO(this int64, p_lifeInterface int64) int64 {
    var l_lifeInterface int64 = p_lifeInterface
    _ = l_lifeInterface
        jm_add_1__hI(l_lifeInterface, jr_i16(1))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

