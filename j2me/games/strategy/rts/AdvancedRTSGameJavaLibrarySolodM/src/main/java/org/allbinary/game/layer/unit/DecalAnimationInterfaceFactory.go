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

// jclass DecalAnimationInterfaceFactory extends Object
var DecalAnimationInterfaceFactory__sinit int64 = 0
var DecalAnimationInterfaceFactory__sv_instance int64 = 0
func DecalAnimationInterfaceFactory__sget_instance() int64 {
    DecalAnimationInterfaceFactory__clinit()
    return DecalAnimationInterfaceFactory__sv_instance
    return 0
}
func DecalAnimationInterfaceFactory__sset_instance(v int64) int64 {
    DecalAnimationInterfaceFactory__clinit()
    DecalAnimationInterfaceFactory__sv_instance = v
    return v
    return 0
}
func DecalAnimationInterfaceFactory__clinit() int64 {
    if (DecalAnimationInterfaceFactory__sinit != 0) {
        return 0
    }
    DecalAnimationInterfaceFactory__sinit = 1
    Object__clinit()
    DecalAnimationInterfaceFactory__sv_instance = DecalAnimationInterfaceFactory__new_0()
    return 0
    return 0
}
func DecalAnimationInterfaceFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func DecalAnimationInterfaceFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return DecalAnimationInterfaceFactory__initFields(this)
    return 0
}
func DecalAnimationInterfaceFactory__new_0() int64 {
    DecalAnimationInterfaceFactory__clinit()
    var this int64 = jnew(jcid_DecalAnimationInterfaceFactory, jsize_DecalAnimationInterfaceFactory)
    _ = this
    DecalAnimationInterfaceFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DecalAnimationInterfaceFactory__s_getInstance_0() int64 {
    DecalAnimationInterfaceFactory__clinit()
        return DecalAnimationInterfaceFactory__sget_instance()
    return 0
    return 0
}
func DecalAnimationInterfaceFactory__m_getAnimationFactory_2__pOO(this int64, p_basicGameResources int64, p_basicColor int64) int64 {
    var l_basicGameResources int64 = p_basicGameResources
    _ = l_basicGameResources
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        var l_animationInterfaceFactoryInterface int64 = 0
        _ = l_animationInterfaceFactoryInterface
        if jt(jb(l_basicColor == jgetf_RED(BasicColorFactory__s_getInstance_0()))) {
            l_animationInterfaceFactoryInterface = jm_get_1__hS(FeaturedAnimationInterfaceFactoryInterfaceFactory__s_getInstance_0(), jgetf_RESOURCE(l_basicGameResources))
            if (jexc != 0) {
    return 0
    }
        } else {
            l_animationInterfaceFactoryInterface = NullRotationAnimationFactory__s_getFactoryInstance_0()
            if (jexc != 0) {
    return 0
    }
        }
        return l_animationInterfaceFactoryInterface
    return 0
    return 0
}

