// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.graphics.opengles.shader

// jclass SimpleCompositeShaderUpdater extends CompositeShaderUpdater
var SimpleCompositeShaderUpdater__sinit int64 = 0
func SimpleCompositeShaderUpdater__clinit() int64 {
    if (SimpleCompositeShaderUpdater__sinit != 0) {
        return 0
    }
    SimpleCompositeShaderUpdater__sinit = 1
    CompositeShaderUpdater__clinit()
    return 0
    return 0
}
func SimpleCompositeShaderUpdater__initFields(this int64) int64 {
    return 0
    return 0
}
func SimpleCompositeShaderUpdater__init_4(this int64, p_uniformBlockArray int64, p_uniformArray int64, p_attributeArray int64, p_attributeHandleArray int64) int64 {
    var l_uniformBlockArray int64 = p_uniformBlockArray
    _ = l_uniformBlockArray
    var l_uniformArray int64 = p_uniformArray
    _ = l_uniformArray
    var l_attributeArray int64 = p_attributeArray
    _ = l_attributeArray
    var l_attributeHandleArray int64 = p_attributeHandleArray
    _ = l_attributeHandleArray
        CompositeShaderUpdater__init_4(this, l_uniformBlockArray, l_uniformArray, l_attributeArray, l_attributeHandleArray)
        if (jexc != 0) {
    return 0
    }
        SimpleCompositeShaderUpdater__initFields(this)
    return 0
    return 0
}
func SimpleCompositeShaderUpdater__new_4(p_uniformBlockArray int64, p_uniformArray int64, p_attributeArray int64, p_attributeHandleArray int64) int64 {
    SimpleCompositeShaderUpdater__clinit()
    var this int64 = jnew(jcid_SimpleCompositeShaderUpdater, jsize_SimpleCompositeShaderUpdater)
    _ = this
    SimpleCompositeShaderUpdater__init_4(this, p_uniformBlockArray, p_uniformArray, p_attributeArray, p_attributeHandleArray)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

