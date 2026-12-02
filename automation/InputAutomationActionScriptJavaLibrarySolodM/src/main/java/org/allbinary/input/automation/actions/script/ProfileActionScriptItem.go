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
// jpackage org.allbinary.input.automation.actions.script
// jclass ProfileActionScriptItem extends DefaultMutableTreeNode implements ProfileActionScriptItemInterface ActionListener
// jfield ProfileActionScriptItem logUtil commonStrings jPopupMenu
var ProfileActionScriptItem__sinit int64 = 0
var ProfileActionScriptItem__sv_EDIT int64 = 0
func ProfileActionScriptItem__sget_EDIT() int64 {
	ProfileActionScriptItem__clinit()
	return ProfileActionScriptItem__sv_EDIT
	return 0
}
func ProfileActionScriptItem__sset_EDIT(v int64) int64 {
	ProfileActionScriptItem__clinit()
	ProfileActionScriptItem__sv_EDIT = v
	return v
	return 0
}
var ProfileActionScriptItem__sv_DELETE int64 = 0
func ProfileActionScriptItem__sget_DELETE() int64 {
	ProfileActionScriptItem__clinit()
	return ProfileActionScriptItem__sv_DELETE
	return 0
}
func ProfileActionScriptItem__sset_DELETE(v int64) int64 {
	ProfileActionScriptItem__clinit()
	ProfileActionScriptItem__sv_DELETE = v
	return v
	return 0
}
var ProfileActionScriptItem__sv_NEW_CONDITION int64 = 0
func ProfileActionScriptItem__sget_NEW_CONDITION() int64 {
	ProfileActionScriptItem__clinit()
	return ProfileActionScriptItem__sv_NEW_CONDITION
	return 0
}
func ProfileActionScriptItem__sset_NEW_CONDITION(v int64) int64 {
	ProfileActionScriptItem__clinit()
	ProfileActionScriptItem__sv_NEW_CONDITION = v
	return v
	return 0
}
var ProfileActionScriptItem__sv_NEW_INPUT int64 = 0
func ProfileActionScriptItem__sget_NEW_INPUT() int64 {
	ProfileActionScriptItem__clinit()
	return ProfileActionScriptItem__sv_NEW_INPUT
	return 0
}
func ProfileActionScriptItem__sset_NEW_INPUT(v int64) int64 {
	ProfileActionScriptItem__clinit()
	ProfileActionScriptItem__sv_NEW_INPUT = v
	return v
	return 0
}
var ProfileActionScriptItem__sv_NEW_OUTPUT int64 = 0
func ProfileActionScriptItem__sget_NEW_OUTPUT() int64 {
	ProfileActionScriptItem__clinit()
	return ProfileActionScriptItem__sv_NEW_OUTPUT
	return 0
}
func ProfileActionScriptItem__sset_NEW_OUTPUT(v int64) int64 {
	ProfileActionScriptItem__clinit()
	ProfileActionScriptItem__sv_NEW_OUTPUT = v
	return v
	return 0
}
var ProfileActionScriptItem__sv_NEW_COLOR_AT int64 = 0
func ProfileActionScriptItem__sget_NEW_COLOR_AT() int64 {
	ProfileActionScriptItem__clinit()
	return ProfileActionScriptItem__sv_NEW_COLOR_AT
	return 0
}
func ProfileActionScriptItem__sset_NEW_COLOR_AT(v int64) int64 {
	ProfileActionScriptItem__clinit()
	ProfileActionScriptItem__sv_NEW_COLOR_AT = v
	return v
	return 0
}
var ProfileActionScriptItem__sv_NEW_TIME_INTERVAL int64 = 0
func ProfileActionScriptItem__sget_NEW_TIME_INTERVAL() int64 {
	ProfileActionScriptItem__clinit()
	return ProfileActionScriptItem__sv_NEW_TIME_INTERVAL
	return 0
}
func ProfileActionScriptItem__sset_NEW_TIME_INTERVAL(v int64) int64 {
	ProfileActionScriptItem__clinit()
	ProfileActionScriptItem__sv_NEW_TIME_INTERVAL = v
	return v
	return 0
}
var ProfileActionScriptItem__sv_NEW_ALWAYS int64 = 0
func ProfileActionScriptItem__sget_NEW_ALWAYS() int64 {
	ProfileActionScriptItem__clinit()
	return ProfileActionScriptItem__sv_NEW_ALWAYS
	return 0
}
func ProfileActionScriptItem__sset_NEW_ALWAYS(v int64) int64 {
	ProfileActionScriptItem__clinit()
	ProfileActionScriptItem__sv_NEW_ALWAYS = v
	return v
	return 0
}
var ProfileActionScriptItem__sv_NEW_KEY_INPUT int64 = 0
func ProfileActionScriptItem__sget_NEW_KEY_INPUT() int64 {
	ProfileActionScriptItem__clinit()
	return ProfileActionScriptItem__sv_NEW_KEY_INPUT
	return 0
}
func ProfileActionScriptItem__sset_NEW_KEY_INPUT(v int64) int64 {
	ProfileActionScriptItem__clinit()
	ProfileActionScriptItem__sv_NEW_KEY_INPUT = v
	return v
	return 0
}
var ProfileActionScriptItem__sv_NEW_MOUSE_INPUT int64 = 0
func ProfileActionScriptItem__sget_NEW_MOUSE_INPUT() int64 {
	ProfileActionScriptItem__clinit()
	return ProfileActionScriptItem__sv_NEW_MOUSE_INPUT
	return 0
}
func ProfileActionScriptItem__sset_NEW_MOUSE_INPUT(v int64) int64 {
	ProfileActionScriptItem__clinit()
	ProfileActionScriptItem__sv_NEW_MOUSE_INPUT = v
	return v
	return 0
}
var ProfileActionScriptItem__sv_NEW_JOYSTICK_INPUT int64 = 0
func ProfileActionScriptItem__sget_NEW_JOYSTICK_INPUT() int64 {
	ProfileActionScriptItem__clinit()
	return ProfileActionScriptItem__sv_NEW_JOYSTICK_INPUT
	return 0
}
func ProfileActionScriptItem__sset_NEW_JOYSTICK_INPUT(v int64) int64 {
	ProfileActionScriptItem__clinit()
	ProfileActionScriptItem__sv_NEW_JOYSTICK_INPUT = v
	return v
	return 0
}
var ProfileActionScriptItem__sv_NEW_IMAGE_OUTPUT int64 = 0
func ProfileActionScriptItem__sget_NEW_IMAGE_OUTPUT() int64 {
	ProfileActionScriptItem__clinit()
	return ProfileActionScriptItem__sv_NEW_IMAGE_OUTPUT
	return 0
}
func ProfileActionScriptItem__sset_NEW_IMAGE_OUTPUT(v int64) int64 {
	ProfileActionScriptItem__clinit()
	ProfileActionScriptItem__sv_NEW_IMAGE_OUTPUT = v
	return v
	return 0
}
func ProfileActionScriptItem__clinit() int64 {
	if (ProfileActionScriptItem__sinit != 0) {
		return 0
	}
	ProfileActionScriptItem__sinit = 1
	DefaultMutableTreeNode__clinit()
	ProfileActionScriptItem__sv_EDIT = jr_literal(&jls_1d25946a96dc, "Edit")
	ProfileActionScriptItem__sv_DELETE = jr_literal(&jls_a62d464f7d78, "Delete")
	ProfileActionScriptItem__sv_NEW_CONDITION = jr_literal(&jls_104623cf3bd7, "New Condition")
	ProfileActionScriptItem__sv_NEW_INPUT = jr_literal(&jls_9830ca80f80e, "New Input")
	ProfileActionScriptItem__sv_NEW_OUTPUT = jr_literal(&jls_4712be24b540, "New Output")
	ProfileActionScriptItem__sv_NEW_COLOR_AT = jr_literal(&jls_cff56748d9d8, "Color At")
	ProfileActionScriptItem__sv_NEW_TIME_INTERVAL = jr_literal(&jls_ce1d80b75344, "Time Interval")
	ProfileActionScriptItem__sv_NEW_ALWAYS = jr_literal(&jls_a37d77d7bc95, "Always On/Off")
	ProfileActionScriptItem__sv_NEW_KEY_INPUT = jr_literal(&jls_3d01a3025971, "Key")
	ProfileActionScriptItem__sv_NEW_MOUSE_INPUT = jr_literal(&jls_d5a2fa626914, "Mouse")
	ProfileActionScriptItem__sv_NEW_JOYSTICK_INPUT = jr_literal(&jls_a5e113e0cf91, "Joystick")
	ProfileActionScriptItem__sv_NEW_IMAGE_OUTPUT = jr_literal(&jls_10c1b972191c, "Image")
	return 0
	return 0
}
func ProfileActionScriptItem__initFields(this int64) int64 {
	ProfileActionScriptItem__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ProfileActionScriptItem__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ProfileActionScriptItem__init_2(this int64, p_label int64, p_node int64) int64 {
	var l_label int64 = p_label
	_ = l_label
	var l_node int64 = p_node
	_ = l_node
	DefaultMutableTreeNode__init_1(this, l_label)
	if (jexc != 0) {
		return 0
	}
	ProfileActionScriptItem__initFields(this)
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(ProfileActionScriptItem__uget_logUtil(this), jr_concat(jr_literal(&jls_00cc65aa6e1c, "Label: "), l_label), this, jgetf_CONSTRUCTOR(ProfileActionScriptItem__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ProfileActionScriptItem__new_2(p_label int64, p_node int64) int64 {
	ProfileActionScriptItem__clinit()
	var this int64 = jnew(jcid_ProfileActionScriptItem, jsize_ProfileActionScriptItem)
	_ = this
	ProfileActionScriptItem__init_2(this, p_label, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ProfileActionScriptItem__init_1(this int64, p_label int64) int64 {
	var l_label int64 = p_label
	_ = l_label
	DefaultMutableTreeNode__init_1(this, l_label)
	if (jexc != 0) {
		return 0
	}
	ProfileActionScriptItem__initFields(this)
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(ProfileActionScriptItem__uget_logUtil(this), jr_concat(jr_literal(&jls_00cc65aa6e1c, "Label: "), l_label), this, jgetf_CONSTRUCTOR(ProfileActionScriptItem__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ProfileActionScriptItem__new_1(p_label int64) int64 {
	ProfileActionScriptItem__clinit()
	var this int64 = jnew(jcid_ProfileActionScriptItem, jsize_ProfileActionScriptItem)
	_ = this
	ProfileActionScriptItem__init_1(this, p_label)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ProfileActionScriptItem__m_init_0(this int64) int64 {
	jm_setJPopupMenu_1__hO(this, JPopupMenu__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_jMenuItemEdit int64 = JMenuItem__new_1(ProfileActionScriptItem__uget_EDIT(this))
	_ = l_jMenuItemEdit
	if (jexc != 0) {
		return 0
	}
	var l_jMenuItemDelete int64 = JMenuItem__new_1(ProfileActionScriptItem__uget_DELETE(this))
	_ = l_jMenuItemDelete
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(l_jMenuItemEdit, this)
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(l_jMenuItemDelete, this)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(jm_getJPopupMenu_0(this), l_jMenuItemEdit)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(jm_getJPopupMenu_0(this), l_jMenuItemDelete)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ProfileActionScriptItem__m_process_1__pO(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	jthrow(RuntimeException__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ProfileActionScriptItem__m_getJPopupMenu_0(this int64) int64 {
	return ProfileActionScriptItem__uget_jPopupMenu(this)
	return 0
	return 0
}
func ProfileActionScriptItem__m_showDialog_0(this int64) int64 {
	jthrow(RuntimeException__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ProfileActionScriptItem__m_actionPerformed_1__pO(this int64, p_actionEvent int64) int64 {
	var l_actionEvent int64 = p_actionEvent
	_ = l_actionEvent
	if jt(jb((jm_compareTo_1__hS(jm_getActionCommand_0(l_actionEvent), ProfileActionScriptItem__sget_EDIT()) == 0))) {
		jm_showDialog_0(this)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func ProfileActionScriptItem__m_setJPopupMenu_1__pO(this int64, p_jPopupMenu int64) int64 {
	var l_jPopupMenu int64 = p_jPopupMenu
	_ = l_jPopupMenu
	ProfileActionScriptItem__uset_jPopupMenu(this, l_jPopupMenu)
	return 0
	return 0
}
var jls_1d25946a96dc int64 = 0
var jls_a62d464f7d78 int64 = 0
var jls_104623cf3bd7 int64 = 0
var jls_9830ca80f80e int64 = 0
var jls_4712be24b540 int64 = 0
var jls_cff56748d9d8 int64 = 0
var jls_ce1d80b75344 int64 = 0
var jls_a37d77d7bc95 int64 = 0
var jls_3d01a3025971 int64 = 0
var jls_d5a2fa626914 int64 = 0
var jls_a5e113e0cf91 int64 = 0
var jls_10c1b972191c int64 = 0
var jls_00cc65aa6e1c int64 = 0

