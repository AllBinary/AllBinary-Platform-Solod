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
// jpackage org.allbinary.game.layer

// jclass SpriteFactory extends Object implements SpriteFactoryInterface
// jfield SpriteFactory logUtil
var SpriteFactory__sinit int64 = 0
var SpriteFactory__sv_instance int64 = 0
func SpriteFactory__sget_instance() int64 {
    SpriteFactory__clinit()
    return SpriteFactory__sv_instance
    return 0
}
func SpriteFactory__sset_instance(v int64) int64 {
    SpriteFactory__clinit()
    SpriteFactory__sv_instance = v
    return v
    return 0
}
func SpriteFactory__clinit() int64 {
    if (SpriteFactory__sinit != 0) {
        return 0
    }
    SpriteFactory__sinit = 1
    Object__clinit()
    SpriteFactory__sv_instance = SpriteFactory__new_0()
    return 0
    return 0
}
func SpriteFactory__initFields(this int64) int64 {
    SpriteFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SpriteFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SpriteFactory__initFields(this)
    return 0
}
func SpriteFactory__new_0() int64 {
    SpriteFactory__clinit()
    var this int64 = jnew(jcid_SpriteFactory, jsize_SpriteFactory)
    _ = this
    SpriteFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SpriteFactory__s_getInstance_0() int64 {
    SpriteFactory__clinit()
        return SpriteFactory__sget_instance()
    return 0
    return 0
}
func SpriteFactory__m_createSprite_3__pOII(this int64, p_image int64, p_frameWidth int64, p_frameHeight int64) int64 {
    var l_image int64 = p_image
    _ = l_image
    var l_frameWidth int64 = p_frameWidth
    _ = l_frameWidth
    var l_frameHeight int64 = p_frameHeight
    _ = l_frameHeight
        return Sprite__new_3(l_image, l_frameWidth, l_frameHeight)
    return 0
    return 0
}

