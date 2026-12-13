// Generated Code Do Not Modify
// jpackage org.allbinary.configuration

// jclass ApplicationConfiguration extends Object
// jfield ApplicationConfiguration logUtil fullscreen showTitleBar progressBarView
var ApplicationConfiguration__sinit int64 = 0
var ApplicationConfiguration__sv_instance int64 = 0
func ApplicationConfiguration__sget_instance() int64 {
    ApplicationConfiguration__clinit()
    return ApplicationConfiguration__sv_instance
    return 0
}
func ApplicationConfiguration__sset_instance(v int64) int64 {
    ApplicationConfiguration__clinit()
    ApplicationConfiguration__sv_instance = v
    return v
    return 0
}
func ApplicationConfiguration__clinit() int64 {
    if (ApplicationConfiguration__sinit != 0) {
        return 0
    }
    ApplicationConfiguration__sinit = 1
    Object__clinit()
    ApplicationConfiguration__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func ApplicationConfiguration__initFields(this int64) int64 {
    ApplicationConfiguration__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ApplicationConfiguration__uset_fullscreen(this, 1)
    if (jexc != 0) {
        return 0
    }
    ApplicationConfiguration__uset_showTitleBar(this, 0)
    if (jexc != 0) {
        return 0
    }
    ApplicationConfiguration__uset_progressBarView(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ApplicationConfiguration__s_getInstance_0() int64 {
    ApplicationConfiguration__clinit()
        if jt(jb(ApplicationConfiguration__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            ApplicationConfiguration__sset_instance(ApplicationConfiguration__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return ApplicationConfiguration__sget_instance()
    return 0
    return 0
}
func ApplicationConfiguration__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ApplicationConfiguration__initFields(this)
        for {
            jm_read_0(this)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(ApplicationConfiguration__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ApplicationConfiguration__new_0() int64 {
    ApplicationConfiguration__clinit()
    var this int64 = jnew(jcid_ApplicationConfiguration, jsize_ApplicationConfiguration)
    _ = this
    ApplicationConfiguration__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ApplicationConfiguration__m_read_0(this int64) int64 {
        jm_setFullscreen_1__hZ(this, 1)
        if (jexc != 0) {
    return 0
    }
        jm_setProgressBarView_1__hZ(this, 0)
        if (jexc != 0) {
    return 0
    }
        jm_setShowTitleBar_1__hZ(this, 0)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(ApplicationConfiguration__uget_logUtil(this), jr_concat(jr_literal(&jls_e0f3e5010595, "Read Configuration: "), jm_toString_0(this)), this, jr_literal(&jls_0b6a56e380f4, "read"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ApplicationConfiguration__m_write_0(this int64) int64 {
    return 0
    return 0
}
func ApplicationConfiguration__m_update_1__pO(this int64, p_gameFeature int64) int64 {
    var l_gameFeature int64 = p_gameFeature
    _ = l_gameFeature
        if jt(jb(l_gameFeature == jgetf_FULL_SCREEN(MainFeatureFactory__s_getInstance_0()))) {
            var l_features int64 = Features__s_getInstance_0()
            _ = l_features
            if (jexc != 0) {
    return 0
    }
            if jt(jm_isFeature_1__hO__xFeature(l_features, l_gameFeature)) {
                if jt(jnot(jm_isFullscreen_0(this))) {
                    jm_setFullscreen_1__hZ(this, 1)
                    if (jexc != 0) {
    return 0
    }
                    jm_write_0(this)
                    if (jexc != 0) {
    return 0
    }
                }
            } else {
                if jt(jm_isFullscreen_0(this)) {
                    jm_setFullscreen_1__hZ(this, 0)
                    if (jexc != 0) {
    return 0
    }
                    jm_write_0(this)
                    if (jexc != 0) {
    return 0
    }
                }
            }
        }
    return 0
    return 0
}
func ApplicationConfiguration__m_setFullscreen_1__pZ(this int64, p_fullscreen int64) int64 {
    var l_fullscreen int64 = p_fullscreen
    _ = l_fullscreen
        ApplicationConfiguration__uset_fullscreen(this, l_fullscreen)
    return 0
    return 0
}
func ApplicationConfiguration__m_isFullscreen_0(this int64) int64 {
        return ApplicationConfiguration__uget_fullscreen(this)
    return 0
    return 0
}
func ApplicationConfiguration__m_setShowTitleBar_1__pZ(this int64, p_showTitleBar int64) int64 {
    var l_showTitleBar int64 = p_showTitleBar
    _ = l_showTitleBar
        ApplicationConfiguration__uset_showTitleBar(this, l_showTitleBar)
    return 0
    return 0
}
func ApplicationConfiguration__m_isShowTitleBar_0(this int64) int64 {
        return ApplicationConfiguration__uget_showTitleBar(this)
    return 0
    return 0
}
func ApplicationConfiguration__m_setProgressBarView_1__pZ(this int64, p_progressBarView int64) int64 {
    var l_progressBarView int64 = p_progressBarView
    _ = l_progressBarView
        ApplicationConfiguration__uset_progressBarView(this, l_progressBarView)
    return 0
    return 0
}
func ApplicationConfiguration__m_isProgressBarView_0(this int64) int64 {
        return ApplicationConfiguration__uget_progressBarView(this)
    return 0
    return 0
}
func ApplicationConfiguration__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c5c0adddcfb7, "isFullscreen: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isFullscreen_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ce593fca5353, " isProgressBarView: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isProgressBarView_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_023ad5f3b743, " isShowTitleBar: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isShowTitleBar_0(this))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_e0f3e5010595 int64 = 0
var jls_0b6a56e380f4 int64 = 0
var jls_c5c0adddcfb7 int64 = 0
var jls_ce593fca5353 int64 = 0
var jls_023ad5f3b743 int64 = 0

