// Generated Code Do Not Modify
// jpackage org.allbinary.game.configuration.feature

// jclass MultiPlayerGameFeatureFactory extends Object
var MultiPlayerGameFeatureFactory__sinit int64 = 0
var MultiPlayerGameFeatureFactory__sv_instance int64 = 0
func MultiPlayerGameFeatureFactory__sget_instance() int64 {
    MultiPlayerGameFeatureFactory__clinit()
    return MultiPlayerGameFeatureFactory__sv_instance
    return 0
}
func MultiPlayerGameFeatureFactory__sset_instance(v int64) int64 {
    MultiPlayerGameFeatureFactory__clinit()
    MultiPlayerGameFeatureFactory__sv_instance = v
    return v
    return 0
}
func MultiPlayerGameFeatureFactory__clinit() int64 {
    if (MultiPlayerGameFeatureFactory__sinit != 0) {
        return 0
    }
    MultiPlayerGameFeatureFactory__sinit = 1
    Object__clinit()
    MultiPlayerGameFeatureFactory__sv_instance = MultiPlayerGameFeatureFactory__new_0()
    return 0
    return 0
}
func MultiPlayerGameFeatureFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func MultiPlayerGameFeatureFactory__s_getInstance_0() int64 {
    MultiPlayerGameFeatureFactory__clinit()
        return MultiPlayerGameFeatureFactory__sget_instance()
    return 0
    return 0
}
func MultiPlayerGameFeatureFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    MultiPlayerGameFeatureFactory__initFields(this)
    return 0
    return 0
}
func MultiPlayerGameFeatureFactory__new_0() int64 {
    MultiPlayerGameFeatureFactory__clinit()
    var this int64 = jnew(jcid_MultiPlayerGameFeatureFactory, jsize_MultiPlayerGameFeatureFactory)
    _ = this
    MultiPlayerGameFeatureFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MultiPlayerGameFeatureFactory__m_addCommands_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        var l_gameCommandsFactory int64 = GameCommandsFactory__s_getInstance_0()
        _ = l_gameCommandsFactory
        if (jexc != 0) {
    return 0
    }
        var l_canvas int64 = l_anyType
        _ = l_canvas
        jm_addCommand_1__hU(l_canvas, jgetf_QUIT_COMMAND(l_gameCommandsFactory))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

