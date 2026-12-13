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

// jclass ImageCacheFactory extends Object
var ImageCacheFactory__sinit int64 = 0
var ImageCacheFactory__sv_IMAGE_CACHE int64 = 0
func ImageCacheFactory__sget_IMAGE_CACHE() int64 {
    ImageCacheFactory__clinit()
    return ImageCacheFactory__sv_IMAGE_CACHE
    return 0
}
func ImageCacheFactory__sset_IMAGE_CACHE(v int64) int64 {
    ImageCacheFactory__clinit()
    ImageCacheFactory__sv_IMAGE_CACHE = v
    return v
    return 0
}
func ImageCacheFactory__clinit() int64 {
    if (ImageCacheFactory__sinit != 0) {
        return 0
    }
    ImageCacheFactory__sinit = 1
    Object__clinit()
    ImageCacheFactory__sv_IMAGE_CACHE = ImageCache__new_0()
    return 0
    return 0
}
func ImageCacheFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func ImageCacheFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ImageCacheFactory__initFields(this)
    return 0
}
func ImageCacheFactory__new_0() int64 {
    ImageCacheFactory__clinit()
    var this int64 = jnew(jcid_ImageCacheFactory, jsize_ImageCacheFactory)
    _ = this
    ImageCacheFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageCacheFactory__s_getInstance_0() int64 {
    ImageCacheFactory__clinit()
        return ImageCacheFactory__sget_IMAGE_CACHE()
    return 0
    return 0
}
func ImageCacheFactory__s_init_0() int64 {
    ImageCacheFactory__clinit()
    return 0
    return 0
}

