//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.game.displayable.screen
// jclass LicenseRegistrationTextBox extends CustomTextBox
// jfield LicenseRegistrationTextBox logUtil pleaseWaitPaintable paintable
var LicenseRegistrationTextBox__sinit int64 = 0
var LicenseRegistrationTextBox__sv_DISPLAY_COMMAND int64 = 0
func LicenseRegistrationTextBox__sget_DISPLAY_COMMAND() int64 {
	LicenseRegistrationTextBox__clinit()
	return LicenseRegistrationTextBox__sv_DISPLAY_COMMAND
	return 0
}
func LicenseRegistrationTextBox__sset_DISPLAY_COMMAND(v int64) int64 {
	LicenseRegistrationTextBox__clinit()
	LicenseRegistrationTextBox__sv_DISPLAY_COMMAND = v
	return v
	return 0
}
var LicenseRegistrationTextBox__sv_SUBMIT_COMMAND int64 = 0
func LicenseRegistrationTextBox__sget_SUBMIT_COMMAND() int64 {
	LicenseRegistrationTextBox__clinit()
	return LicenseRegistrationTextBox__sv_SUBMIT_COMMAND
	return 0
}
func LicenseRegistrationTextBox__sset_SUBMIT_COMMAND(v int64) int64 {
	LicenseRegistrationTextBox__clinit()
	LicenseRegistrationTextBox__sv_SUBMIT_COMMAND = v
	return v
	return 0
}
func LicenseRegistrationTextBox__clinit() int64 {
	if (LicenseRegistrationTextBox__sinit != 0) {
		return 0
	}
	LicenseRegistrationTextBox__sinit = 1
	CustomTextBox__clinit()
	LicenseRegistrationTextBox__sv_DISPLAY_COMMAND = Command__new_4(jr_literal(&jls_85e0dc5f7d87, "Register"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 3)
	LicenseRegistrationTextBox__sv_SUBMIT_COMMAND = Command__new_4(jr_literal(&jls_f8b4e77d8282, "Submit"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 3)
	return 0
	return 0
}
func LicenseRegistrationTextBox__initFields(this int64) int64 {
	LicenseRegistrationTextBox__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	LicenseRegistrationTextBox__uset_pleaseWaitPaintable(this, SimpleTextPaintable__new_2(jgetf_PLEASE_WAIT(LicenseRegistrationTextBox__uget_commonStrings(this)), jgetf_WHITE(BasicColorFactory__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	LicenseRegistrationTextBox__uset_paintable(this, NullPaintable__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LicenseRegistrationTextBox__init_3(this int64, p_cmdListener int64, p_backgrounBasicColor int64, p_foregroundBasicColor int64) int64 {
	var l_cmdListener int64 = p_cmdListener
	_ = l_cmdListener
	var l_backgrounBasicColor int64 = p_backgrounBasicColor
	_ = l_backgrounBasicColor
	var l_foregroundBasicColor int64 = p_foregroundBasicColor
	_ = l_foregroundBasicColor
	CustomTextBox__init_8(this, l_cmdListener, jr_literal(&jls_11786f1985e9, "Enter Registration Code:"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), 60, TextField__sget_ANY(), Font__s_getDefaultFont_0(), l_backgrounBasicColor, l_foregroundBasicColor)
	if (jexc != 0) {
		return 0
	}
	LicenseRegistrationTextBox__initFields(this)
	return 0
	return 0
}
func LicenseRegistrationTextBox__new_3(p_cmdListener int64, p_backgrounBasicColor int64, p_foregroundBasicColor int64) int64 {
	LicenseRegistrationTextBox__clinit()
	var this int64 = jnew(jcid_LicenseRegistrationTextBox, jsize_LicenseRegistrationTextBox)
	_ = this
	LicenseRegistrationTextBox__init_3(this, p_cmdListener, p_backgrounBasicColor, p_foregroundBasicColor)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LicenseRegistrationTextBox__m_initCommands_1__pO(this int64, p_cmdListener int64) int64 {
	var l_cmdListener int64 = p_cmdListener
	_ = l_cmdListener
	jm_removeAllCommands_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_addCommand_1__hU(this, jgetf_CLOSE_AND_SHOW_GAME_CANVAS(GameCommandsFactory__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_addCommand_1__hU(this, jgetf_TOGGLE_KEYBOARD(GameCommandsFactory__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_addCommand_1__hO(this, LicenseRegistrationTextBox__uget_SUBMIT_COMMAND(this))
	if (jexc != 0) {
		return 0
	}
	jm_setCommandListener_1__hO(this, l_cmdListener)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LicenseRegistrationTextBox__m_open_0(this int64) int64 {
	for {
		var l_virtualKeyboardEventHandler int64 = VirtualKeyboardEventHandler__s_getInstance_0()
		_ = l_virtualKeyboardEventHandler
		if (jexc != 0) {
			break
		}
		jm_fireEvent_1__hU(l_virtualKeyboardEventHandler, jgetf_SHOW_EVENT(l_virtualKeyboardEventHandler))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(LicenseRegistrationTextBox__uget_logUtil(this), jgetf_EXCEPTION(LicenseRegistrationTextBox__uget_commonStrings(this)), this, jr_literal(&jls_23f2f712a248, "open"), l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	CustomTextBox__m_open_0(this)
	if (jexc != 0) {
		return 0
	}
	LicenseRegistrationTextBox__uset_paintable(this, NullPaintable__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	jm_repaint_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LicenseRegistrationTextBox__m_close_0(this int64) int64 {
	for {
		var l_virtualKeyboardEventHandler int64 = VirtualKeyboardEventHandler__s_getInstance_0()
		_ = l_virtualKeyboardEventHandler
		if (jexc != 0) {
			break
		}
		jm_fireEvent_1__hU(l_virtualKeyboardEventHandler, jgetf_HIDE_EVENT(l_virtualKeyboardEventHandler))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(LicenseRegistrationTextBox__uget_logUtil(this), jgetf_EXCEPTION(LicenseRegistrationTextBox__uget_commonStrings(this)), this, jr_literal(&jls_23f2f712a248, "open"), l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	LicenseRegistrationTextBox__uset_paintable(this, LicenseRegistrationTextBox__uget_pleaseWaitPaintable(this))
	jm_repaint_0(this)
	if (jexc != 0) {
		return 0
	}
	CustomTextBox__m_close_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LicenseRegistrationTextBox__m_paint_1__pO(this int64, p_graphics int64) int64 {
	var l_graphics int64 = p_graphics
	_ = l_graphics
	CustomTextBox__m_paint_1__hO(this, l_graphics)
	if (jexc != 0) {
		return 0
	}
	jm_paint_1__hO(LicenseRegistrationTextBox__uget_paintable(this), l_graphics)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LicenseRegistrationTextBox__m_submit_0(this int64) int64 {
	var l_commandListener int64 = jm_getCustomCommandListener_0(this)
	_ = l_commandListener
	if (jexc != 0) {
		return 0
	}
	jm_commandAction_2__hOO(l_commandListener, LicenseRegistrationTextBox__uget_SUBMIT_COMMAND(this), this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_85e0dc5f7d87 int64 = 0
var jls_f8b4e77d8282 int64 = 0
var jls_11786f1985e9 int64 = 0
var jls_23f2f712a248 int64 = 0

