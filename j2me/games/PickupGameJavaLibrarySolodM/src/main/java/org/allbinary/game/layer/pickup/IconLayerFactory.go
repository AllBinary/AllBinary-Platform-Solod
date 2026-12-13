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
// jpackage org.allbinary.game.layer.pickup

// jclass IconLayerFactory extends Object
var IconLayerFactory__sinit int64 = 0
func IconLayerFactory__clinit() int64 {
    if (IconLayerFactory__sinit != 0) {
        return 0
    }
    IconLayerFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func IconLayerFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func IconLayerFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return IconLayerFactory__initFields(this)
    return 0
}
func IconLayerFactory__new_0() int64 {
    IconLayerFactory__clinit()
    var this int64 = jnew(jcid_IconLayerFactory, jsize_IconLayerFactory)
    _ = this
    IconLayerFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func IconLayerFactory__s_getInstance_3__pOII(p_animationInterface int64, p_width int64, p_height int64) int64 {
    IconLayerFactory__clinit()
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        return IconLayer__new_3(l_animationInterface, l_width, l_height)
    return 0
    return 0
}

