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
// jpackage org.allbinary.graphics.opengles

// jclass OpenGLFeatureFactory extends Object
// jfield OpenGLFeatureFactory OPENGL_OPTIONS OPENGL OPENGL_SURFACE_VIEW OPENGL_2D OPENGL_3D OPENGL_2D_AND_3D OPENGL_AUTO_SELECT OPENGL_MINIMUM OPENGL_AS_GAME_THREAD OPENGL_AND_GAME_HAVE_DIFFERENT_THREADS IMAGE_COLOR_DEPTH_4444 IMAGE_COLOR_DEPTH_8888 IMAGE_COLOR_DEPTH_565 OPENGL_COLOR_DEPTH_4444 OPENGL_COLOR_DEPTH_8888 OPENGL_COLOR_DEPTH_565 OPENGL_DRAW_TEXTURE OPENGL_VERTEX_BUFFER_OBJECT OPENGL_SIMPLE_OBJECT3D_PROCESSOR OPENGL_COMPLEX_OBJECT3D_PROCESSOR OPENGL_SIMPLE_TEXTURE_PROCESSOR OPENGL_COMPLEX_TEXTURE_PROCESSOR
var OpenGLFeatureFactory__sinit int64 = 0
var OpenGLFeatureFactory__sv_instance int64 = 0
func OpenGLFeatureFactory__sget_instance() int64 {
    OpenGLFeatureFactory__clinit()
    return OpenGLFeatureFactory__sv_instance
    return 0
}
func OpenGLFeatureFactory__sset_instance(v int64) int64 {
    OpenGLFeatureFactory__clinit()
    OpenGLFeatureFactory__sv_instance = v
    return v
    return 0
}
func OpenGLFeatureFactory__clinit() int64 {
    if (OpenGLFeatureFactory__sinit != 0) {
        return 0
    }
    OpenGLFeatureFactory__sinit = 1
    Object__clinit()
    OpenGLFeatureFactory__sv_instance = OpenGLFeatureFactory__new_0()
    return 0
    return 0
}
func OpenGLFeatureFactory__initFields(this int64) int64 {
    OpenGLFeatureFactory__uset_OPENGL_OPTIONS(this, OpenGLFeature__new_1(jr_literal(&jls_0c54b901bdd9, "OpenGL Options")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL(this, OpenGLFeature__new_1(jr_literal(&jls_c50c49ba2705, "OpenGL")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_SURFACE_VIEW(this, OpenGLFeature__new_1(jr_literal(&jls_6ae7156b8be0, "GLSurfaceView")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_2D(this, OpenGLFeature__new_1(jr_literal(&jls_30ec8c452bfe, "OpenGL 2D")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_3D(this, OpenGLFeature__new_1(jr_literal(&jls_f0f6164c8cd4, "OpenGL 3D")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_2D_AND_3D(this, OpenGLFeature__new_1(jr_literal(&jls_90d333f7095f, "OpenGL 2D/3D")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_AUTO_SELECT(this, OpenGLFeature__new_1(jr_literal(&jls_333149ec98d9, "Auto Select")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_MINIMUM(this, OpenGLFeature__new_1(jr_literal(&jls_aee2c2376712, "Minimum")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_AS_GAME_THREAD(this, OpenGLFeature__new_1(jr_literal(&jls_ab9eb88f64f3, "As game thread")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_AND_GAME_HAVE_DIFFERENT_THREADS(this, OpenGLFeature__new_1(jr_literal(&jls_c589d695ae39, "As different threads")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_IMAGE_COLOR_DEPTH_4444(this, OpenGLFeature__new_1(jr_literal(&jls_0765e4fbd389, "4444")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_IMAGE_COLOR_DEPTH_8888(this, OpenGLFeature__new_1(jr_literal(&jls_1b1cf977a0fc, "8888")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_IMAGE_COLOR_DEPTH_565(this, OpenGLFeature__new_1(jr_literal(&jls_09868f003ee3, "565")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_COLOR_DEPTH_4444(this, OpenGLFeature__new_1(jr_literal(&jls_0765e4fbd389, "4444")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_COLOR_DEPTH_8888(this, OpenGLFeature__new_1(jr_literal(&jls_1b1cf977a0fc, "8888")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_COLOR_DEPTH_565(this, OpenGLFeature__new_1(jr_literal(&jls_09868f003ee3, "565")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_DRAW_TEXTURE(this, OpenGLFeature__new_1(jr_literal(&jls_b07ec5f07d36, "GL_OES_draw_texture")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_VERTEX_BUFFER_OBJECT(this, OpenGLFeature__new_1(jr_literal(&jls_fea949e8f138, "vertex_buffer_object")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_SIMPLE_OBJECT3D_PROCESSOR(this, OpenGLFeature__new_1(jr_literal(&jls_c31947cb7dd3, "Simple Object3d Processor")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_COMPLEX_OBJECT3D_PROCESSOR(this, OpenGLFeature__new_1(jr_literal(&jls_24b13fcd49b0, "Complex Object3d Processor")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_SIMPLE_TEXTURE_PROCESSOR(this, OpenGLFeature__new_1(jr_literal(&jls_1b31f8fd76b5, "Simple Texture Processor")))
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__uset_OPENGL_COMPLEX_TEXTURE_PROCESSOR(this, OpenGLFeature__new_1(jr_literal(&jls_98aafd91afb0, "Complex Texture Processor")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OpenGLFeatureFactory__s_getInstance_0() int64 {
    OpenGLFeatureFactory__clinit()
        return OpenGLFeatureFactory__sget_instance()
    return 0
    return 0
}
func OpenGLFeatureFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OpenGLFeatureFactory__initFields(this)
    return 0
    return 0
}
func OpenGLFeatureFactory__new_0() int64 {
    OpenGLFeatureFactory__clinit()
    var this int64 = jnew(jcid_OpenGLFeatureFactory, jsize_OpenGLFeatureFactory)
    _ = this
    OpenGLFeatureFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_0c54b901bdd9 int64 = 0
var jls_c50c49ba2705 int64 = 0
var jls_6ae7156b8be0 int64 = 0
var jls_30ec8c452bfe int64 = 0
var jls_f0f6164c8cd4 int64 = 0
var jls_90d333f7095f int64 = 0
var jls_333149ec98d9 int64 = 0
var jls_aee2c2376712 int64 = 0
var jls_ab9eb88f64f3 int64 = 0
var jls_c589d695ae39 int64 = 0
var jls_0765e4fbd389 int64 = 0
var jls_1b1cf977a0fc int64 = 0
var jls_09868f003ee3 int64 = 0
var jls_b07ec5f07d36 int64 = 0
var jls_fea949e8f138 int64 = 0
var jls_c31947cb7dd3 int64 = 0
var jls_24b13fcd49b0 int64 = 0
var jls_1b31f8fd76b5 int64 = 0
var jls_98aafd91afb0 int64 = 0

