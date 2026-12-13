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
// jpackage org.allbinary.game.commands

// jclass GameCommandsFactory extends Object
// jfield GameCommandsFactory TOGGLE_FULLSCREEN TOGGLE_KEYBOARD SET_MENU_DISPLAYABLE APPLICATION_UPDATE DISPLAY_ABOUT OPEN_WEB_URL CLOSE_OPTIONS DISPLAY_OPTIONS START_TRACE STOP_TRACE DEFAULT_OPTIONS SHOW_GAME_CANVAS CLOSE_AND_SHOW_GAME_CANVAS QUIT_COMMAND RESTART_COMMAND DISPLAY_SAVE_FORM SAVE DISPLAY_LOAD_FORM LOAD_FILE DELETE_FILE EXIT_COMMAND EXIT_WITHOUT_PROGRESS_COMMAND START_COMMAND CONTINUE_COMMAND SELECT_COMMAND FEATURE_UPDATE BUY_COMMAND
var GameCommandsFactory__sinit int64 = 0
var GameCommandsFactory__sv_instance int64 = 0
func GameCommandsFactory__sget_instance() int64 {
    GameCommandsFactory__clinit()
    return GameCommandsFactory__sv_instance
    return 0
}
func GameCommandsFactory__sset_instance(v int64) int64 {
    GameCommandsFactory__clinit()
    GameCommandsFactory__sv_instance = v
    return v
    return 0
}
func GameCommandsFactory__clinit() int64 {
    if (GameCommandsFactory__sinit != 0) {
        return 0
    }
    GameCommandsFactory__sinit = 1
    Object__clinit()
    GameCommandsFactory__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func GameCommandsFactory__initFields(this int64) int64 {
    GameCommandsFactory__uset_TOGGLE_FULLSCREEN(this, Command__new_4(jr_literal(&jls_a351fdf48959, "Toggle FullScreen"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_TOGGLE_KEYBOARD(this, Command__new_4(jr_literal(&jls_b744a284c825, "Keyboard"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_SET_MENU_DISPLAYABLE(this, Command__new_4(jr_literal(&jls_4750e0cc81ec, "Set Menu Displayable"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_APPLICATION_UPDATE(this, Command__new_4(jgetf_UPDATE(CommonStrings__s_getInstance_0()), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_DISPLAY_ABOUT(this, Command__new_4(jgetf_ABOUT(CanvasStrings__s_getInstance_0()), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 2))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_OPEN_WEB_URL(this, Command__new_4(jr_literal(&jls_4a689c04e22c, "Open Web URL"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 2))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_CLOSE_OPTIONS(this, Command__new_4(jr_literal(&jls_9b5de3251b3d, "Back"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_DISPLAY_OPTIONS(this, Command__new_4(jgetf_OPTIONS(CanvasStrings__s_getInstance_0()), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 2))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_START_TRACE(this, Command__new_4(jr_literal(&jls_9ee30acc73f7, "Start Trace"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_STOP_TRACE(this, Command__new_4(jr_literal(&jls_bf022340ef43, "Stop Trace"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_DEFAULT_OPTIONS(this, Command__new_4(jr_literal(&jls_80bfe8b5b0c5, "Default"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_SHOW_GAME_CANVAS(this, Command__new_4(jr_literal(&jls_23679ff9ad9b, "Back to Game"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_CLOSE_AND_SHOW_GAME_CANVAS(this, Command__new_4(jr_literal(&jls_9b5de3251b3d, "Back"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_QUIT_COMMAND(this, Command__new_4(jr_literal(&jls_bb6a3ec33c31, "Quit"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_STOP(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_RESTART_COMMAND(this, Command__new_4(jr_literal(&jls_e269fec32a70, "Restart"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 0))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_DISPLAY_SAVE_FORM(this, Command__new_4(jr_literal(&jls_2a5995cefeed, "Save To"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 3))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_SAVE(this, Command__new_4(jr_literal(&jls_f71e688777e6, "Save"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 3))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_DISPLAY_LOAD_FORM(this, Command__new_4(jr_literal(&jls_3588cc64ec8e, "Load"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 3))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_LOAD_FILE(this, Command__new_4(jr_literal(&jls_37c6e887ce42, "Load File"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 3))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_DELETE_FILE(this, Command__new_4(jr_literal(&jls_9e6f8d6efc40, "Delete File"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_EXIT_COMMAND(this, Command__new_4(jr_literal(&jls_be3f1ce41f53, "Exit"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_EXIT(), 2))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_EXIT_WITHOUT_PROGRESS_COMMAND(this, Command__new_4(jr_literal(&jls_954e5051c72a, "Exit Without Progress"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_EXIT(), 2))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_START_COMMAND(this, Command__new_4(jgetf_START(CommonStrings__s_getInstance_0()), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_CONTINUE_COMMAND(this, Command__new_4(jr_literal(&jls_5049716dd293, "Continue"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_SELECT_COMMAND(this, Command__new_4(jr_literal(&jls_227721da0061, "Select"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_FEATURE_UPDATE(this, Command__new_4(jr_literal(&jls_0e75c66d82fb, "Feature Update"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__uset_BUY_COMMAND(this, Command__new_4(jr_literal(&jls_76d4bf00621e, "BUY"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameCommandsFactory__s_getInstance_0() int64 {
    GameCommandsFactory__clinit()
        if jt(jb(GameCommandsFactory__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            GameCommandsFactory__sset_instance(GameCommandsFactory__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return GameCommandsFactory__sget_instance()
    return 0
    return 0
}
func GameCommandsFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameCommandsFactory__initFields(this)
    return 0
    return 0
}
func GameCommandsFactory__new_0() int64 {
    GameCommandsFactory__clinit()
    var this int64 = jnew(jcid_GameCommandsFactory, jsize_GameCommandsFactory)
    _ = this
    GameCommandsFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_a351fdf48959 int64 = 0
var jls_b744a284c825 int64 = 0
var jls_4750e0cc81ec int64 = 0
var jls_4a689c04e22c int64 = 0
var jls_9b5de3251b3d int64 = 0
var jls_9ee30acc73f7 int64 = 0
var jls_bf022340ef43 int64 = 0
var jls_80bfe8b5b0c5 int64 = 0
var jls_23679ff9ad9b int64 = 0
var jls_bb6a3ec33c31 int64 = 0
var jls_e269fec32a70 int64 = 0
var jls_2a5995cefeed int64 = 0
var jls_f71e688777e6 int64 = 0
var jls_3588cc64ec8e int64 = 0
var jls_37c6e887ce42 int64 = 0
var jls_9e6f8d6efc40 int64 = 0
var jls_be3f1ce41f53 int64 = 0
var jls_954e5051c72a int64 = 0
var jls_5049716dd293 int64 = 0
var jls_227721da0061 int64 = 0
var jls_0e75c66d82fb int64 = 0
var jls_76d4bf00621e int64 = 0

