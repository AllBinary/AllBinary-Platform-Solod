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
// jpackage org.allbinary.animation.caption

// jclass CaptionResources extends Object
var CaptionResources__sinit int64 = 0
var CaptionResources__sv_RESOURCE int64 = 0
func CaptionResources__sget_RESOURCE() int64 {
    CaptionResources__clinit()
    return CaptionResources__sv_RESOURCE
    return 0
}
func CaptionResources__sset_RESOURCE(v int64) int64 {
    CaptionResources__clinit()
    CaptionResources__sv_RESOURCE = v
    return v
    return 0
}
func CaptionResources__clinit() int64 {
    if (CaptionResources__sinit != 0) {
        return 0
    }
    CaptionResources__sinit = 1
    Object__clinit()
    CaptionResources__sv_RESOURCE = jr_literal(&jls_2df57822bd88, "/character_message_bubbled_box.png")
    return 0
    return 0
}
func CaptionResources__initFields(this int64) int64 {
    return 0
    return 0
}
func CaptionResources__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CaptionResources__initFields(this)
    return 0
}
func CaptionResources__new_0() int64 {
    CaptionResources__clinit()
    var this int64 = jnew(jcid_CaptionResources, jsize_CaptionResources)
    _ = this
    CaptionResources__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_2df57822bd88 int64 = 0

