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
// jpackage org.allbinary.image.opengles

// jclass OpenGLImageCacheFactory extends Object
var OpenGLImageCacheFactory__sinit int64 = 0
var OpenGLImageCacheFactory__sv_IMAGE_CACHE int64 = 0
func OpenGLImageCacheFactory__sget_IMAGE_CACHE() int64 {
    OpenGLImageCacheFactory__clinit()
    return OpenGLImageCacheFactory__sv_IMAGE_CACHE
    return 0
}
func OpenGLImageCacheFactory__sset_IMAGE_CACHE(v int64) int64 {
    OpenGLImageCacheFactory__clinit()
    OpenGLImageCacheFactory__sv_IMAGE_CACHE = v
    return v
    return 0
}
func OpenGLImageCacheFactory__clinit() int64 {
    if (OpenGLImageCacheFactory__sinit != 0) {
        return 0
    }
    OpenGLImageCacheFactory__sinit = 1
    Object__clinit()
    OpenGLImageCacheFactory__sv_IMAGE_CACHE = ImageCache__sget_NULL_IMAGE_CACHE()
    return 0
    return 0
}
func OpenGLImageCacheFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func OpenGLImageCacheFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return OpenGLImageCacheFactory__initFields(this)
    return 0
}
func OpenGLImageCacheFactory__new_0() int64 {
    OpenGLImageCacheFactory__clinit()
    var this int64 = jnew(jcid_OpenGLImageCacheFactory, jsize_OpenGLImageCacheFactory)
    _ = this
    OpenGLImageCacheFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLImageCacheFactory__s_getInstance_0() int64 {
    OpenGLImageCacheFactory__clinit()
        return OpenGLImageCacheFactory__sget_IMAGE_CACHE()
    return 0
    return 0
}
func OpenGLImageCacheFactory__s_init_0() int64 {
    OpenGLImageCacheFactory__clinit()
        if jt(jb(OpenGLImageCacheFactory__sget_IMAGE_CACHE() == 0)) {
        }
    return 0
    return 0
}

