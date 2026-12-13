// 
// AllBinary Open License Version 1 
// Copyright (c) 2002 AllBinary 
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

// jclass LayerCaptionResources extends Object
// jfield LayerCaptionResources RESOURCE
var LayerCaptionResources__sinit int64 = 0
var LayerCaptionResources__sv_instance int64 = 0
func LayerCaptionResources__sget_instance() int64 {
    LayerCaptionResources__clinit()
    return LayerCaptionResources__sv_instance
    return 0
}
func LayerCaptionResources__sset_instance(v int64) int64 {
    LayerCaptionResources__clinit()
    LayerCaptionResources__sv_instance = v
    return v
    return 0
}
func LayerCaptionResources__clinit() int64 {
    if (LayerCaptionResources__sinit != 0) {
        return 0
    }
    LayerCaptionResources__sinit = 1
    Object__clinit()
    LayerCaptionResources__sv_instance = LayerCaptionResources__new_0()
    return 0
    return 0
}
func LayerCaptionResources__initFields(this int64) int64 {
    LayerCaptionResources__uset_RESOURCE(this, jr_literal(&jls_1cedc34a3ae6, "/unit_message_bubbled_box.png"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LayerCaptionResources__s_getInstance_0() int64 {
    LayerCaptionResources__clinit()
        return LayerCaptionResources__sget_instance()
    return 0
    return 0
}
func LayerCaptionResources__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LayerCaptionResources__initFields(this)
    return 0
    return 0
}
func LayerCaptionResources__new_0() int64 {
    LayerCaptionResources__clinit()
    var this int64 = jnew(jcid_LayerCaptionResources, jsize_LayerCaptionResources)
    _ = this
    LayerCaptionResources__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_1cedc34a3ae6 int64 = 0

