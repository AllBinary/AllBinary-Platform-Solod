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

// jclass PlatformShaderComposite extends ShaderComposite
var PlatformShaderComposite__sinit int64 = 0
func PlatformShaderComposite__clinit() int64 {
    if (PlatformShaderComposite__sinit != 0) {
        return 0
    }
    PlatformShaderComposite__sinit = 1
    ShaderComposite__clinit()
    return 0
    return 0
}
func PlatformShaderComposite__initFields(this int64) int64 {
    return 0
    return 0
}
func PlatformShaderComposite__init_7(this int64, p_requiresOpenGLVersion int64, p_shaderArray int64, p_compositeShaderUpdater int64, p_shaderInitializer int64, p_modelViewProjection int64, p_colorOpenGLProcessor int64, p_vertexOpenGLProcessor int64) int64 {
    var l_requiresOpenGLVersion int64 = p_requiresOpenGLVersion
    _ = l_requiresOpenGLVersion
    var l_shaderArray int64 = p_shaderArray
    _ = l_shaderArray
    var l_compositeShaderUpdater int64 = p_compositeShaderUpdater
    _ = l_compositeShaderUpdater
    var l_shaderInitializer int64 = p_shaderInitializer
    _ = l_shaderInitializer
    var l_modelViewProjection int64 = p_modelViewProjection
    _ = l_modelViewProjection
    var l_colorOpenGLProcessor int64 = p_colorOpenGLProcessor
    _ = l_colorOpenGLProcessor
    var l_vertexOpenGLProcessor int64 = p_vertexOpenGLProcessor
    _ = l_vertexOpenGLProcessor
        ShaderComposite__init_8(this, l_requiresOpenGLVersion, l_shaderArray, l_compositeShaderUpdater, l_shaderInitializer, l_modelViewProjection, l_colorOpenGLProcessor, l_vertexOpenGLProcessor, NullOpenGLProcessorFactory__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
        PlatformShaderComposite__initFields(this)
    return 0
    return 0
}
func PlatformShaderComposite__new_7(p_requiresOpenGLVersion int64, p_shaderArray int64, p_compositeShaderUpdater int64, p_shaderInitializer int64, p_modelViewProjection int64, p_colorOpenGLProcessor int64, p_vertexOpenGLProcessor int64) int64 {
    PlatformShaderComposite__clinit()
    var this int64 = jnew(jcid_PlatformShaderComposite, jsize_PlatformShaderComposite)
    _ = this
    PlatformShaderComposite__init_7(this, p_requiresOpenGLVersion, p_shaderArray, p_compositeShaderUpdater, p_shaderInitializer, p_modelViewProjection, p_colorOpenGLProcessor, p_vertexOpenGLProcessor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

