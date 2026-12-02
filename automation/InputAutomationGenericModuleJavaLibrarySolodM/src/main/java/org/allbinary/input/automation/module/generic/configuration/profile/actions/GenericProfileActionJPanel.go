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
// jpackage org.allbinary.input.automation.module.generic.configuration.profile.actions
// jclass GenericProfileActionJPanel extends JPanel
// jfield GenericProfileActionJPanel logUtil genericProfileAction genericProfileActionScriptJPanel blankProfileActionScriptJPanel genericProfileActionScriptJScrollPane ifJLabel newAlwaysJButton newColorAtJButton newTimeIntervalJButton
var GenericProfileActionJPanel__sinit int64 = 0
func GenericProfileActionJPanel__clinit() int64 {
	if (GenericProfileActionJPanel__sinit != 0) {
		return 0
	}
	GenericProfileActionJPanel__sinit = 1
	JPanel__clinit()
	return 0
	return 0
}
func GenericProfileActionJPanel__initFields(this int64) int64 {
	GenericProfileActionJPanel__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActionJPanel__init_0(this int64) int64 {
	JPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionJPanel__initFields(this)
	jm_initComponents_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActionJPanel__new_0() int64 {
	GenericProfileActionJPanel__clinit()
	var this int64 = jnew(jcid_GenericProfileActionJPanel, jsize_GenericProfileActionJPanel)
	_ = this
	GenericProfileActionJPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActionJPanel__m_updateProfileActionUI_0(this int64) int64 {
	jm_removeAll_0(GenericProfileActionJPanel__uget_blankProfileActionScriptJPanel(this))
	if (jexc != 0) {
		return 0
	}
	var l_genericProfileActionScriptJPanel int64 = GenericProfileActionScriptJPanel__new_0()
	_ = l_genericProfileActionScriptJPanel
	if (jexc != 0) {
		return 0
	}
	jm_set_1__hO(JTreeInterfaceFactory__s_getInstance_0(), l_genericProfileActionScriptJPanel)
	if (jexc != 0) {
		return 0
	}
	jm_setGenericProfileActionScriptJPanel_1__hO(this, l_genericProfileActionScriptJPanel)
	if (jexc != 0) {
		return 0
	}
	jm_setGenericProfileActionScript_1__hU(jm_getGenericProfileActionScriptJPanel_0(this), jm_getGenericProfileActionScript_0(jm_getGenericProfileAction_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_updateJTree_0(jm_getGenericProfileActionScriptJPanel_0(this))
	if (jexc != 0) {
		return 0
	}
	var l_layout int64 = jm_getLayout_0(GenericProfileActionJPanel__uget_blankProfileActionScriptJPanel(this))
	_ = l_layout
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_layout, jm_addComponent_4__hOUUU(jm_addGap_3__hIII(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), 0, 395, Short__sget_MAX_VALUE()), jm_getGenericProfileActionScriptJPanel_0(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE()))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_layout, jm_addComponent_4__hOUUU(jm_addGap_3__hIII(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), 0, 256, Short__sget_MAX_VALUE()), jm_getGenericProfileActionScriptJPanel_0(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE()))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(GenericProfileActionJPanel__uget_logUtil(this), jr_literal(&jls_a983674cd8a0, "Updated UI"), this, jr_literal(&jls_00b4d67b478d, "updateUI"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActionJPanel__m_getGenericProfileAction_0(this int64) int64 {
	return GenericProfileActionJPanel__uget_genericProfileAction(this)
	return 0
	return 0
}
func GenericProfileActionJPanel__m_setGenericProfileAction_1__pO(this int64, p_genericProfileAction int64) int64 {
	var l_genericProfileAction int64 = p_genericProfileAction
	_ = l_genericProfileAction
	GenericProfileActionJPanel__uset_genericProfileAction(this, l_genericProfileAction)
	return 0
	return 0
}
func GenericProfileActionJPanel__m_getGenericProfileActionScriptJPanel_0(this int64) int64 {
	return GenericProfileActionJPanel__uget_genericProfileActionScriptJPanel(this)
	return 0
	return 0
}
func GenericProfileActionJPanel__m_setGenericProfileActionScriptJPanel_1__pO(this int64, p_genericProfileActionScriptJPanel int64) int64 {
	var l_genericProfileActionScriptJPanel int64 = p_genericProfileActionScriptJPanel
	_ = l_genericProfileActionScriptJPanel
	GenericProfileActionJPanel__uset_genericProfileActionScriptJPanel(this, l_genericProfileActionScriptJPanel)
	return 0
	return 0
}
func GenericProfileActionJPanel__m_initComponents_0(this int64) int64 {
	GenericProfileActionJPanel__uset_genericProfileActionScriptJScrollPane(this, JScrollPane__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionJPanel__uset_blankProfileActionScriptJPanel(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionJPanel__uset_ifJLabel(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionJPanel__uset_newColorAtJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionJPanel__uset_newTimeIntervalJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionJPanel__uset_newAlwaysJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionJPanel__u_setMinimumSize_1__hO(this, Dimension__new_2(440, 275))
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionJPanel__u_setPreferredSize_1__hO(this, Dimension__new_2(440, 275))
	if (jexc != 0) {
		return 0
	}
	jm_setPreferredSize_1__hO(GenericProfileActionJPanel__uget_genericProfileActionScriptJScrollPane(this), Dimension__new_2(474, 270))
	if (jexc != 0) {
		return 0
	}
	jm_setMinimumSize_1__hO(GenericProfileActionJPanel__uget_blankProfileActionScriptJPanel(this), Dimension__new_2(400, 200))
	if (jexc != 0) {
		return 0
	}
	var l_blankProfileActionScriptJPanelLayout int64 = GroupLayout__new_1(GenericProfileActionJPanel__uget_blankProfileActionScriptJPanel(this))
	_ = l_blankProfileActionScriptJPanelLayout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(GenericProfileActionJPanel__uget_blankProfileActionScriptJPanel(this), l_blankProfileActionScriptJPanelLayout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_blankProfileActionScriptJPanelLayout, jm_addGap_3__hIII(jm_createParallelGroup_1__hU(l_blankProfileActionScriptJPanelLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), 0, 9996, Short__sget_MAX_VALUE()))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_blankProfileActionScriptJPanelLayout, jm_addGap_3__hIII(jm_createParallelGroup_1__hU(l_blankProfileActionScriptJPanelLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), 0, 9967, Short__sget_MAX_VALUE()))
	if (jexc != 0) {
		return 0
	}
	jm_setViewportView_1__hO(GenericProfileActionJPanel__uget_genericProfileActionScriptJScrollPane(this), GenericProfileActionJPanel__uget_blankProfileActionScriptJPanel(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericProfileActionJPanel__uget_ifJLabel(this), jr_literal(&jls_a5f79a558593, "Conditions:"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericProfileActionJPanel__uget_newColorAtJButton(this), jr_literal(&jls_d2b67deec9e3, "Color Range At"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericProfileActionJPanel__uget_newColorAtJButton(this), GenericProfileActionJPanel_1__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericProfileActionJPanel__uget_newTimeIntervalJButton(this), jr_literal(&jls_ce1d80b75344, "Time Interval"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericProfileActionJPanel__uget_newTimeIntervalJButton(this), GenericProfileActionJPanel_2__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(GenericProfileActionJPanel__uget_newAlwaysJButton(this), jr_literal(&jls_a37d77d7bc95, "Always On/Off"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(GenericProfileActionJPanel__uget_newAlwaysJButton(this), GenericProfileActionJPanel_3__new_1(this))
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
	jm_setHorizontalGroup_1__hU(l_layout, jm_addComponent_4__hOUII(jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addContainerGap_2__hII(jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_layout), GenericProfileActionJPanel__uget_ifJLabel(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), GenericProfileActionJPanel__uget_newColorAtJButton(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), GenericProfileActionJPanel__uget_newTimeIntervalJButton(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), GenericProfileActionJPanel__uget_newAlwaysJButton(this)), 61, Short__sget_MAX_VALUE())), GenericProfileActionJPanel__uget_genericProfileActionScriptJScrollPane(this), GroupLayout__sget_DEFAULT_SIZE(), 440, Short__sget_MAX_VALUE()))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_layout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_4__hOUII(jm_addPreferredGap_1__hU(jm_addGroup_1__hU(jm_createSequentialGroup_0(l_layout), jm_addComponent_1__hO(jm_addComponent_1__hO(jm_addComponent_1__hO(jm_addComponent_4__hOUIU(jm_createParallelGroup_1__hU(l_layout, jgetf_BASELINE(GroupLayout__sget_Alignment())), GenericProfileActionJPanel__uget_ifJLabel(this), GroupLayout__sget_PREFERRED_SIZE(), 14, GroupLayout__sget_PREFERRED_SIZE()), GenericProfileActionJPanel__uget_newColorAtJButton(this)), GenericProfileActionJPanel__uget_newTimeIntervalJButton(this)), GenericProfileActionJPanel__uget_newAlwaysJButton(this))), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), GenericProfileActionJPanel__uget_genericProfileActionScriptJScrollPane(this), GroupLayout__sget_DEFAULT_SIZE(), 246, Short__sget_MAX_VALUE())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActionJPanel__m_newTimeIntervalJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_putF_3__hSOS(GenericProfileActionJPanel__uget_logUtil(this), jr_literal(&jls_288e5c393b1d, "New Time Interval Action Condition"), this, jr_literal(&jls_5d1155fb71f0, "newTimeIntervalJButtonActionPerformed"))
	if (jexc != 0) {
		return 0
	}
	jm_addCondition_1__hO(jm_getGenericProfileActionScript_0(jm_getGenericProfileAction_0(this)), TimeIntervalActionScriptCondition__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_updateProfileActionUI_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActionJPanel__m_newAlwaysJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_putF_3__hSOS(GenericProfileActionJPanel__uget_logUtil(this), jr_literal(&jls_0466de9cdb6f, "New EveryTime Action Condition"), this, jr_literal(&jls_30d5bfb54520, "newEveryTimeJButtonActionPerformed"))
	if (jexc != 0) {
		return 0
	}
	jm_addCondition_1__hO(jm_getGenericProfileActionScript_0(jm_getGenericProfileAction_0(this)), AlwaysActionScriptCondition__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_updateProfileActionUI_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericProfileActionJPanel__m_newColorAtJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_putF_3__hSOS(GenericProfileActionJPanel__uget_logUtil(this), jr_literal(&jls_8397832cad8f, "New Color At Action Condition"), this, jr_literal(&jls_102fe29af425, "newColorAtJButtonActionPerformed"))
	if (jexc != 0) {
		return 0
	}
	jm_addCondition_1__hO(jm_getGenericProfileActionScript_0(jm_getGenericProfileAction_0(this)), ColorAtActionScriptCondition__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_updateProfileActionUI_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericProfileActionJPanel_1 extends ActionListener
// jfield GenericProfileActionJPanel_1 jouter
// jouter GenericProfileActionJPanel_1 GenericProfileActionJPanel
func GenericProfileActionJPanel_1__clinit() int64 {
	return 0
	return 0
}
func GenericProfileActionJPanel_1__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericProfileActionJPanel_1__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericProfileActionJPanel_1, jsize_GenericProfileActionJPanel_1)
	_ = this
	GenericProfileActionJPanel_1__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionJPanel_1__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActionJPanel_1__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericProfileActionJPanel_1__u_newColorAtJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericProfileActionJPanel_2 extends ActionListener
// jfield GenericProfileActionJPanel_2 jouter
// jouter GenericProfileActionJPanel_2 GenericProfileActionJPanel
func GenericProfileActionJPanel_2__clinit() int64 {
	return 0
	return 0
}
func GenericProfileActionJPanel_2__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericProfileActionJPanel_2__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericProfileActionJPanel_2, jsize_GenericProfileActionJPanel_2)
	_ = this
	GenericProfileActionJPanel_2__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionJPanel_2__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActionJPanel_2__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericProfileActionJPanel_2__u_newTimeIntervalJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass GenericProfileActionJPanel_3 extends ActionListener
// jfield GenericProfileActionJPanel_3 jouter
// jouter GenericProfileActionJPanel_3 GenericProfileActionJPanel
func GenericProfileActionJPanel_3__clinit() int64 {
	return 0
	return 0
}
func GenericProfileActionJPanel_3__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericProfileActionJPanel_3__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_GenericProfileActionJPanel_3, jsize_GenericProfileActionJPanel_3)
	_ = this
	GenericProfileActionJPanel_3__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GenericProfileActionJPanel_3__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericProfileActionJPanel_3__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	GenericProfileActionJPanel_3__u_newAlwaysJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_a983674cd8a0 int64 = 0
var jls_00b4d67b478d int64 = 0
var jls_a5f79a558593 int64 = 0
var jls_d2b67deec9e3 int64 = 0
var jls_ce1d80b75344 int64 = 0
var jls_a37d77d7bc95 int64 = 0
var jls_288e5c393b1d int64 = 0
var jls_5d1155fb71f0 int64 = 0
var jls_0466de9cdb6f int64 = 0
var jls_30d5bfb54520 int64 = 0
var jls_8397832cad8f int64 = 0
var jls_102fe29af425 int64 = 0

