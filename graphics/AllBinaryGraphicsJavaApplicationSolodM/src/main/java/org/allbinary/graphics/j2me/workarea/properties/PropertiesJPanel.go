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
// jpackage org.allbinary.graphics.j2me.workarea.properties
// jclass PropertiesJPanel extends JPanel
// jfield PropertiesJPanel rotateJButton copyVerticalJButton leftJButton rotateJPanel angleJTextField workAreaPropertiesJPanel modifierJPanel upJButton jPanel8 downJButton jPanel7 rightJButton copyHorizontalJButton
var PropertiesJPanel__sinit int64 = 0
func PropertiesJPanel__clinit() int64 {
	if (PropertiesJPanel__sinit != 0) {
		return 0
	}
	PropertiesJPanel__sinit = 1
	JPanel__clinit()
	return 0
	return 0
}
func PropertiesJPanel__initFields(this int64) int64 {
	return 0
	return 0
}
func PropertiesJPanel__init_0(this int64) int64 {
	JPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__initFields(this)
	jm_initComponents_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PropertiesJPanel__new_0() int64 {
	PropertiesJPanel__clinit()
	var this int64 = jnew(jcid_PropertiesJPanel, jsize_PropertiesJPanel)
	_ = this
	PropertiesJPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PropertiesJPanel__m_set_1__pO(this int64, p_panel int64) int64 {
	var l_panel int64 = p_panel
	_ = l_panel
	jm_add_1__hO(PropertiesJPanel__uget_workAreaPropertiesJPanel(this), l_panel)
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
func PropertiesJPanel__m_initComponents_0(this int64) int64 {
	PropertiesJPanel__uset_workAreaPropertiesJPanel(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__uset_modifierJPanel(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__uset_copyVerticalJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__uset_copyHorizontalJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__uset_rotateJPanel(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__uset_rotateJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__uset_angleJTextField(this, JTextField__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__uset_jPanel7(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__uset_upJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__uset_downJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__uset_jPanel8(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__uset_leftJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__uset_rightJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__u_setLayout_1__hO(this, GridLayout__new_2(2, 1))
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(PropertiesJPanel__uget_workAreaPropertiesJPanel(this), GridLayout__new_0())
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__u_add_1__hO(this, PropertiesJPanel__uget_workAreaPropertiesJPanel(this))
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(PropertiesJPanel__uget_modifierJPanel(this), GridLayout__new_2(6, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setFont_1__hO(PropertiesJPanel__uget_copyVerticalJButton(this), Font__new_3(jr_literal(&jls_4b42f2092bb8, "Dialog"), 0, 10))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(PropertiesJPanel__uget_copyVerticalJButton(this), jr_literal(&jls_b6c90cce86b1, "Copy Vertical"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(PropertiesJPanel__uget_modifierJPanel(this), PropertiesJPanel__uget_copyVerticalJButton(this))
	if (jexc != 0) {
		return 0
	}
	jm_setFont_1__hO(PropertiesJPanel__uget_copyHorizontalJButton(this), Font__new_3(jr_literal(&jls_4b42f2092bb8, "Dialog"), 0, 10))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(PropertiesJPanel__uget_copyHorizontalJButton(this), jr_literal(&jls_2d7f236eb802, "Copy Horizontal"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(PropertiesJPanel__uget_modifierJPanel(this), PropertiesJPanel__uget_copyHorizontalJButton(this))
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(PropertiesJPanel__uget_rotateJPanel(this), GridLayout__new_2(1, 2))
	if (jexc != 0) {
		return 0
	}
	jm_setFont_1__hO(PropertiesJPanel__uget_rotateJButton(this), Font__new_3(jr_literal(&jls_4b42f2092bb8, "Dialog"), 0, 10))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(PropertiesJPanel__uget_rotateJButton(this), jr_literal(&jls_13ca58ff1c8a, "Rotate"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(PropertiesJPanel__uget_rotateJPanel(this), PropertiesJPanel__uget_rotateJButton(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(PropertiesJPanel__uget_angleJTextField(this), jr_literal(&jls_2efe6af761ac, "Angle"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(PropertiesJPanel__uget_rotateJPanel(this), PropertiesJPanel__uget_angleJTextField(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(PropertiesJPanel__uget_modifierJPanel(this), PropertiesJPanel__uget_rotateJPanel(this))
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(PropertiesJPanel__uget_jPanel7(this), GridLayout__new_2(1, 2))
	if (jexc != 0) {
		return 0
	}
	jm_setFont_1__hO(PropertiesJPanel__uget_upJButton(this), Font__new_3(jr_literal(&jls_4b42f2092bb8, "Dialog"), 0, 10))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(PropertiesJPanel__uget_upJButton(this), jr_literal(&jls_aa60cead56e2, "Up"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(PropertiesJPanel__uget_jPanel7(this), PropertiesJPanel__uget_upJButton(this))
	if (jexc != 0) {
		return 0
	}
	jm_setFont_1__hO(PropertiesJPanel__uget_downJButton(this), Font__new_3(jr_literal(&jls_4b42f2092bb8, "Dialog"), 0, 10))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(PropertiesJPanel__uget_downJButton(this), jr_literal(&jls_f19e8e73c190, "Down"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(PropertiesJPanel__uget_jPanel7(this), PropertiesJPanel__uget_downJButton(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(PropertiesJPanel__uget_modifierJPanel(this), PropertiesJPanel__uget_jPanel7(this))
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(PropertiesJPanel__uget_jPanel8(this), GridLayout__new_2(1, 2))
	if (jexc != 0) {
		return 0
	}
	jm_setFont_1__hO(PropertiesJPanel__uget_leftJButton(this), Font__new_3(jr_literal(&jls_4b42f2092bb8, "Dialog"), 0, 10))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(PropertiesJPanel__uget_leftJButton(this), jr_literal(&jls_469f5a76b1dc, "Left"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(PropertiesJPanel__uget_jPanel8(this), PropertiesJPanel__uget_leftJButton(this))
	if (jexc != 0) {
		return 0
	}
	jm_setFont_1__hO(PropertiesJPanel__uget_rightJButton(this), Font__new_3(jr_literal(&jls_4b42f2092bb8, "Dialog"), 0, 10))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(PropertiesJPanel__uget_rightJButton(this), jr_literal(&jls_f7f50f8ff441, "Right"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(PropertiesJPanel__uget_jPanel8(this), PropertiesJPanel__uget_rightJButton(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(PropertiesJPanel__uget_modifierJPanel(this), PropertiesJPanel__uget_jPanel8(this))
	if (jexc != 0) {
		return 0
	}
	PropertiesJPanel__u_add_1__hO(this, PropertiesJPanel__uget_modifierJPanel(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_4b42f2092bb8 int64 = 0
var jls_b6c90cce86b1 int64 = 0
var jls_2d7f236eb802 int64 = 0
var jls_13ca58ff1c8a int64 = 0
var jls_2efe6af761ac int64 = 0
var jls_aa60cead56e2 int64 = 0
var jls_f19e8e73c190 int64 = 0
var jls_469f5a76b1dc int64 = 0
var jls_f7f50f8ff441 int64 = 0

