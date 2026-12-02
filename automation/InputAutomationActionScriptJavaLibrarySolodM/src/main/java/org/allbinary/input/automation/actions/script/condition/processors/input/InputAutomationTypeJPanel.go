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
// jpackage org.allbinary.input.automation.actions.script.condition.processors.input
// jclass InputAutomationTypeJPanel extends JPanel
// jfield InputAutomationTypeJPanel inputAutomationTypeJComboBox jLabel1
var InputAutomationTypeJPanel__sinit int64 = 0
func InputAutomationTypeJPanel__clinit() int64 {
	if (InputAutomationTypeJPanel__sinit != 0) {
		return 0
	}
	InputAutomationTypeJPanel__sinit = 1
	JPanel__clinit()
	return 0
	return 0
}
func InputAutomationTypeJPanel__initFields(this int64) int64 {
	return 0
	return 0
}
func InputAutomationTypeJPanel__init_0(this int64) int64 {
	JPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationTypeJPanel__initFields(this)
	jm_initComponents_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationTypeJPanel__new_0() int64 {
	InputAutomationTypeJPanel__clinit()
	var this int64 = jnew(jcid_InputAutomationTypeJPanel, jsize_InputAutomationTypeJPanel)
	_ = this
	InputAutomationTypeJPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationTypeJPanel__m_getInputAutomationTypeJComboBox_0(this int64) int64 {
	return InputAutomationTypeJPanel__uget_inputAutomationTypeJComboBox(this)
	return 0
	return 0
}
func InputAutomationTypeJPanel__m_setInputAutomationTypeJComboBox_1__pO(this int64, p_inputAutomationTypeJComboBox int64) int64 {
	var l_inputAutomationTypeJComboBox int64 = p_inputAutomationTypeJComboBox
	_ = l_inputAutomationTypeJComboBox
	InputAutomationTypeJPanel__uset_inputAutomationTypeJComboBox(this, l_inputAutomationTypeJComboBox)
	return 0
	return 0
}
func InputAutomationTypeJPanel__m_initComponents_0(this int64) int64 {
	InputAutomationTypeJPanel__uset_inputAutomationTypeJComboBox(this, JComboBox__new_0())
	if (jexc != 0) {
		return 0
	}
	InputAutomationTypeJPanel__uset_jLabel1(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setModel_1__hO(InputAutomationTypeJPanel__uget_inputAutomationTypeJComboBox(this), DefaultComboBoxModel__new_1(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(4), 0, jr_literal(&jls_446e3a36d373, "DirectX")), 1, jr_literal(&jls_72cd9716e5df, "DirectX 8")), 2, jr_literal(&jls_bc466956e02e, "Low Level")), 3, jr_literal(&jls_9904122d42a8, "Java Robot"))))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(InputAutomationTypeJPanel__uget_jLabel1(this), jr_literal(&jls_c198b21ab5a4, "Input Type:"))
	if (jexc != 0) {
		return 0
	}
	var l_layout int64 = GroupLayout__new_1(this)
	_ = l_layout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(this, l_layout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_layout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_4__hOIII(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_layout), InputAutomationTypeJPanel__uget_jLabel1(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), InputAutomationTypeJPanel__uget_inputAutomationTypeJComboBox(this), 0, 98, Short__sget_MAX_VALUE())))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_layout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_4__hOUUU(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_layout, jgetf_BASELINE(GroupLayout__sget_Alignment())), InputAutomationTypeJPanel__uget_jLabel1(this)), InputAutomationTypeJPanel__uget_inputAutomationTypeJComboBox(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_446e3a36d373 int64 = 0
var jls_72cd9716e5df int64 = 0
var jls_bc466956e02e int64 = 0
var jls_9904122d42a8 int64 = 0
var jls_c198b21ab5a4 int64 = 0

