// Generated Code Do Not Modify
// jpackage org.platform.opengl

// jclass OpenGLGLU extends Object
var OpenGLGLU__sinit int64 = 0
var OpenGLGLU__sv_instance int64 = 0
func OpenGLGLU__sget_instance() int64 {
    OpenGLGLU__clinit()
    return OpenGLGLU__sv_instance
    return 0
}
func OpenGLGLU__sset_instance(v int64) int64 {
    OpenGLGLU__clinit()
    OpenGLGLU__sv_instance = v
    return v
    return 0
}
func OpenGLGLU__clinit() int64 {
    if (OpenGLGLU__sinit != 0) {
        return 0
    }
    OpenGLGLU__sinit = 1
    Object__clinit()
    OpenGLGLU__sv_instance = OpenGLGLU__new_0()
    return 0
    return 0
}
func OpenGLGLU__initFields(this int64) int64 {
    return 0
    return 0
}
func OpenGLGLU__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return OpenGLGLU__initFields(this)
    return 0
}
func OpenGLGLU__new_0() int64 {
    OpenGLGLU__clinit()
    var this int64 = jnew(jcid_OpenGLGLU, jsize_OpenGLGLU)
    _ = this
    OpenGLGLU__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLGLU__s_getInstance_0() int64 {
    OpenGLGLU__clinit()
        return OpenGLGLU__sget_instance()
    return 0
    return 0
}
func OpenGLGLU__m_gluLookAt_10__pODDDDDDDDD(this int64, p_gl int64, p_eyeX int64, p_eyeY int64, p_eyeZ int64, p_centerX int64, p_centerY int64, p_centerZ int64, p_upX int64, p_upY int64, p_upZ int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_eyeX int64 = p_eyeX
    _ = l_eyeX
    var l_eyeY int64 = p_eyeY
    _ = l_eyeY
    var l_eyeZ int64 = p_eyeZ
    _ = l_eyeZ
    var l_centerX int64 = p_centerX
    _ = l_centerX
    var l_centerY int64 = p_centerY
    _ = l_centerY
    var l_centerZ int64 = p_centerZ
    _ = l_centerZ
    var l_upX int64 = p_upX
    _ = l_upX
    var l_upY int64 = p_upY
    _ = l_upY
    var l_upZ int64 = p_upZ
    _ = l_upZ
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OpenGLGLU__m_gluProject_12__pODDDAIAIAIAI(this int64, p_gl int64, p_objX int64, p_objY int64, p_objZ int64, p_model int64, p_modelOffset int64, p_project int64, p_projectOffset int64, p_view int64, p_viewOffset int64, p_win int64, p_winOffset int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_objX int64 = p_objX
    _ = l_objX
    var l_objY int64 = p_objY
    _ = l_objY
    var l_objZ int64 = p_objZ
    _ = l_objZ
    var l_model int64 = p_model
    _ = l_model
    var l_modelOffset int64 = p_modelOffset
    _ = l_modelOffset
    var l_project int64 = p_project
    _ = l_project
    var l_projectOffset int64 = p_projectOffset
    _ = l_projectOffset
    var l_view int64 = p_view
    _ = l_view
    var l_viewOffset int64 = p_viewOffset
    _ = l_viewOffset
    var l_win int64 = p_win
    _ = l_win
    var l_winOffset int64 = p_winOffset
    _ = l_winOffset
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OpenGLGLU__m_gluUnProject_12__pODDDAIAIAIAI(this int64, p_gl int64, p_winX int64, p_winY int64, p_winZ int64, p_model int64, p_modelOffset int64, p_project int64, p_projectOffset int64, p_view int64, p_viewOffset int64, p_obj int64, p_objOffset int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_winX int64 = p_winX
    _ = l_winX
    var l_winY int64 = p_winY
    _ = l_winY
    var l_winZ int64 = p_winZ
    _ = l_winZ
    var l_model int64 = p_model
    _ = l_model
    var l_modelOffset int64 = p_modelOffset
    _ = l_modelOffset
    var l_project int64 = p_project
    _ = l_project
    var l_projectOffset int64 = p_projectOffset
    _ = l_projectOffset
    var l_view int64 = p_view
    _ = l_view
    var l_viewOffset int64 = p_viewOffset
    _ = l_viewOffset
    var l_obj int64 = p_obj
    _ = l_obj
    var l_objOffset int64 = p_objOffset
    _ = l_objOffset
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OpenGLGLU__m_glFrustumf_7__pODDDDDD(this int64, p_gl int64, p_lt int64, p_rt int64, p_btm int64, p_top int64, p_zNear int64, p_zFar int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_lt int64 = p_lt
    _ = l_lt
    var l_rt int64 = p_rt
    _ = l_rt
    var l_btm int64 = p_btm
    _ = l_btm
    var l_top int64 = p_top
    _ = l_top
    var l_zNear int64 = p_zNear
    _ = l_zNear
    var l_zFar int64 = p_zFar
    _ = l_zFar
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

