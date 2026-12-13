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
// jpackage org.allbinary.image

// jclass IndexedAnimationToImageArrayUtil extends Object
var IndexedAnimationToImageArrayUtil__sinit int64 = 0
func IndexedAnimationToImageArrayUtil__clinit() int64 {
    if (IndexedAnimationToImageArrayUtil__sinit != 0) {
        return 0
    }
    IndexedAnimationToImageArrayUtil__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func IndexedAnimationToImageArrayUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func IndexedAnimationToImageArrayUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return IndexedAnimationToImageArrayUtil__initFields(this)
    return 0
}
func IndexedAnimationToImageArrayUtil__new_0() int64 {
    IndexedAnimationToImageArrayUtil__clinit()
    var this int64 = jnew(jcid_IndexedAnimationToImageArrayUtil, jsize_IndexedAnimationToImageArrayUtil)
    _ = this
    IndexedAnimationToImageArrayUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func IndexedAnimationToImageArrayUtil__s_getInstance_3__pIIO(p_width int64, p_height int64, p_sequentialAnimationInterface int64) int64 {
    IndexedAnimationToImageArrayUtil__clinit()
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_sequentialAnimationInterface int64 = p_sequentialAnimationInterface
    _ = l_sequentialAnimationInterface
        var l_size int64 = jm_getAnimationSize_0(l_sequentialAnimationInterface)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_imageArray int64 = jr_newArray(l_size)
        _ = l_imageArray
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N71261 bool = true
_ = jfirst_N71261
            for {
                if (!jfirst_N71261) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N71261 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_setFrame_1__hI(l_sequentialAnimationInterface, l_index)
            if (jexc != 0) {
    break
    }
            jr_aset(l_imageArray, l_index, jm_getInstanceWH_3__hIIO__xint_int_IndexedAnimation(AnimationFrameToImageUtil__s_getInstance_0(), l_width, l_height, l_sequentialAnimationInterface))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_imageArray
    return 0
    return 0
}

