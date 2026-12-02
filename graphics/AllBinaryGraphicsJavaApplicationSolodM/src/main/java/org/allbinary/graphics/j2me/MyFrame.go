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
// jpackage org.allbinary.graphics.j2me
// jclass MyFrame extends JFrame implements FileJDialogListenerInterface HashMapJDialogListenerInterface KeyListener
// jfield MyFrame logUtil commonStrings guiLog xslHelper JAVA_TEMPLATE SAVEEXTENSION JAVAEXTENSION fileJDialog rotateJDialog animateJButton autoDamageJMenuItem autoExplodeJMenuItem autoGrowJMenuItem autoRotateGenerationJMenuItem autoSheildMenuItem autoShrinkJMenuItem centerJMenuItem copyJMenuItem1 exitJMenuItem explodeAllJMenuItem exportJMenuItem1 fileJMenu frameJMenu generateJMenu insertAfterJMenuItem insertBeforeJMenuItem jButton1 jButton2 jButton3 jButton4 jButton41 jButton5 jMenu1 jMenuItem1 jPanel1 jTabbedPane jToolBar1 mainJPanel menuJMenuBar newJMenuItem nextFrameJMenuItem objectJMenu openJButton openJMenuItem playJButton previousFrameJMenuItem removeJMenuItem saveAsJMenuItem saveJButton saveJMenuItem statusJPanel stopJjButton viewJMenu zoomInJMenuItem zoomOutJMenuItem
var MyFrame__sinit int64 = 0
var MyFrame__sv_MAXWORKAREAS int64 = 0
func MyFrame__sget_MAXWORKAREAS() int64 {
	MyFrame__clinit()
	return MyFrame__sv_MAXWORKAREAS
	return 0
}
func MyFrame__sset_MAXWORKAREAS(v int64) int64 {
	MyFrame__clinit()
	MyFrame__sv_MAXWORKAREAS = v
	return v
	return 0
}
var MyFrame__sv_numberOfWorkAreas int64 = 0
func MyFrame__sget_numberOfWorkAreas() int64 {
	MyFrame__clinit()
	return MyFrame__sv_numberOfWorkAreas
	return 0
}
func MyFrame__sset_numberOfWorkAreas(v int64) int64 {
	MyFrame__clinit()
	MyFrame__sv_numberOfWorkAreas = v
	return v
	return 0
}
var MyFrame__sv_PATH int64 = 0
func MyFrame__sget_PATH() int64 {
	MyFrame__clinit()
	return MyFrame__sv_PATH
	return 0
}
func MyFrame__sset_PATH(v int64) int64 {
	MyFrame__clinit()
	MyFrame__sv_PATH = v
	return v
	return 0
}
var MyFrame__sv_SAVE_PATH int64 = 0
func MyFrame__sget_SAVE_PATH() int64 {
	MyFrame__clinit()
	return MyFrame__sv_SAVE_PATH
	return 0
}
func MyFrame__sset_SAVE_PATH(v int64) int64 {
	MyFrame__clinit()
	MyFrame__sv_SAVE_PATH = v
	return v
	return 0
}
var MyFrame__sv_TEMPLATE_EXPORT_PATH int64 = 0
func MyFrame__sget_TEMPLATE_EXPORT_PATH() int64 {
	MyFrame__clinit()
	return MyFrame__sv_TEMPLATE_EXPORT_PATH
	return 0
}
func MyFrame__sset_TEMPLATE_EXPORT_PATH(v int64) int64 {
	MyFrame__clinit()
	MyFrame__sv_TEMPLATE_EXPORT_PATH = v
	return v
	return 0
}
var MyFrame__sv_statusJLabel int64 = 0
func MyFrame__sget_statusJLabel() int64 {
	MyFrame__clinit()
	return MyFrame__sv_statusJLabel
	return 0
}
func MyFrame__sset_statusJLabel(v int64) int64 {
	MyFrame__clinit()
	MyFrame__sv_statusJLabel = v
	return v
	return 0
}
func MyFrame__clinit() int64 {
	if (MyFrame__sinit != 0) {
		return 0
	}
	MyFrame__sinit = 1
	JFrame__clinit()
	MyFrame__sv_MAXWORKAREAS = 10
	MyFrame__sv_numberOfWorkAreas = 0
	MyFrame__sv_PATH = jr_literal(&jls_2541643f1ca7, "G:/mnt/bc/mydev/work/graphics/AllBinaryGraphicsJavaApplication")
	MyFrame__sv_SAVE_PATH = jr_concat(MyFrame__sget_PATH(), jr_literal(&jls_db2d11f4cd1d, "/save"))
	MyFrame__sv_TEMPLATE_EXPORT_PATH = jr_concat(MyFrame__sget_PATH(), jr_literal(&jls_9e00613b0de0, "/templates/export"))
	return 0
	return 0
}
func MyFrame__initFields(this int64) int64 {
	MyFrame__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_guiLog(this, GuiLog__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_xslHelper(this, XslHelper__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_JAVA_TEMPLATE(this, jr_literal(&jls_7bdfd6e0f959, "svgExport.xsl"))
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_SAVEEXTENSION(this, jr_literal(&jls_af355f206fe7, ".gxml"))
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_JAVAEXTENSION(this, jr_literal(&jls_719067b1dd4f, ".javax"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__init_0(this int64) int64 {
	JFrame__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame__initFields(this)
	jm_initComponents_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_setSize_1__hO(this, Dimension__new_2(550, 400))
	if (jexc != 0) {
		return 0
	}
	jm_setSize_1__hO(MyFrame__uget_mainJPanel(this), Dimension__new_2(550, 400))
	if (jexc != 0) {
		return 0
	}
	jm_setSize_1__hO(MyFrame__uget_jTabbedPane(this), Dimension__new_2(550, 400))
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_fileJDialog(this, FileJDialog__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_addFinishedListener_1__hO(MyFrame__uget_fileJDialog(this), this)
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_rotateJDialog(this, RotateJDialog__new_2(this, 0))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__new_0() int64 {
	MyFrame__clinit()
	var this int64 = jnew(jcid_MyFrame, jsize_MyFrame)
	_ = this
	MyFrame__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame__m_initComponents_0(this int64) int64 {
	MyFrame__uset_jToolBar1(this, JToolBar__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_jButton2(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_saveJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_jButton1(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_openJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_jButton3(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_jButton4(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_jButton41(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_jButton5(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_animateJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_playJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_stopJjButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_jPanel1(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_mainJPanel(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_jTabbedPane(this, JTabbedPane__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_statusJPanel(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__sset_statusJLabel(JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_menuJMenuBar(this, JMenuBar__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_fileJMenu(this, JMenu__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_newJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_openJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_saveJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_saveAsJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_exportJMenuItem1(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_exitJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_viewJMenu(this, JMenu__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_zoomInJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_zoomOutJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_objectJMenu(this, JMenu__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_explodeAllJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_frameJMenu(this, JMenu__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_previousFrameJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_nextFrameJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_removeJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_copyJMenuItem1(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_insertAfterJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_insertBeforeJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_generateJMenu(this, JMenu__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_centerJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_autoDamageJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_autoExplodeJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_autoGrowJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_jMenuItem1(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_autoRotateGenerationJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_autoSheildMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_autoShrinkJMenuItem(this, JMenuItem__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__uset_jMenu1(this, JMenu__new_0())
	if (jexc != 0) {
		return 0
	}
	MyFrame__u_addWindowListener_1__hO(this, MyFrame_1__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_jButton2(this), jr_literal(&jls_ea6694867861, "New"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MyFrame__uget_jButton2(this), MyFrame_2__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_jToolBar1(this), MyFrame__uget_jButton2(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_saveJButton(this), jr_literal(&jls_f71e688777e6, "Save"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MyFrame__uget_saveJButton(this), MyFrame_3__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_jToolBar1(this), MyFrame__uget_saveJButton(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_jButton1(this), jr_literal(&jls_2932e842d23f, "Export"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MyFrame__uget_jButton1(this), MyFrame_4__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_jToolBar1(this), MyFrame__uget_jButton1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_openJButton(this), jr_literal(&jls_e15497d58f30, "Open"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MyFrame__uget_openJButton(this), MyFrame_5__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_jToolBar1(this), MyFrame__uget_openJButton(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_jButton3(this), jr_literal(&jls_f52eafa071a8, "Copy"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_jToolBar1(this), MyFrame__uget_jButton3(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_jButton4(this), jr_literal(&jls_fe3478073c61, "Insert Before"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_jToolBar1(this), MyFrame__uget_jButton4(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_jButton41(this), jr_literal(&jls_b2fd1512f5f1, "Insert After"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_jToolBar1(this), MyFrame__uget_jButton41(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_jButton5(this), jr_literal(&jls_a62d464f7d78, "Delete"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_jToolBar1(this), MyFrame__uget_jButton5(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_animateJButton(this), jr_literal(&jls_73178674ec24, "AnimateEdit"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_jToolBar1(this), MyFrame__uget_animateJButton(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_playJButton(this), jr_literal(&jls_5616fc942da8, "Play"))
	if (jexc != 0) {
		return 0
	}
	jm_addMouseListener_1__hO(MyFrame__uget_playJButton(this), MyFrame_6__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_jToolBar1(this), MyFrame__uget_playJButton(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_stopJjButton(this), jr_literal(&jls_fdcb3abb537f, "Stop"))
	if (jexc != 0) {
		return 0
	}
	jm_addMouseListener_1__hO(MyFrame__uget_stopJjButton(this), MyFrame_7__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_jToolBar1(this), MyFrame__uget_stopJjButton(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_2__hOU(MyFrame__u_getContentPane_0(this), MyFrame__uget_jToolBar1(this), BorderLayout__sget_NORTH())
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(MyFrame__uget_jPanel1(this), GridLayout__new_2(1, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(MyFrame__uget_mainJPanel(this), GridLayout__new_2(1, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setMinimumSize_1__hO(MyFrame__uget_jTabbedPane(this), Dimension__new_2(550, 400))
	if (jexc != 0) {
		return 0
	}
	jm_addChangeListener_1__hO(MyFrame__uget_jTabbedPane(this), MyFrame_8__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_mainJPanel(this), MyFrame__uget_jTabbedPane(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_jPanel1(this), MyFrame__uget_mainJPanel(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_2__hOU(MyFrame__u_getContentPane_0(this), MyFrame__uget_jPanel1(this), BorderLayout__sget_CENTER())
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(MyFrame__uget_statusJPanel(this), GridLayout__new_2(1, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__sget_statusJLabel(), jr_literal(&jls_51360c16d096, "Status Bar"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_statusJPanel(this), MyFrame__sget_statusJLabel())
	if (jexc != 0) {
		return 0
	}
	jm_add_2__hOU(MyFrame__u_getContentPane_0(this), MyFrame__uget_statusJPanel(this), BorderLayout__sget_SOUTH())
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_fileJMenu(this), jr_literal(&jls_b1d675682928, "File"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MyFrame__uget_fileJMenu(this), MyFrame_9__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_newJMenuItem(this), jr_literal(&jls_ea6694867861, "New"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MyFrame__uget_newJMenuItem(this), MyFrame_10__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_fileJMenu(this), MyFrame__uget_newJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_openJMenuItem(this), jr_literal(&jls_e15497d58f30, "Open"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MyFrame__uget_openJMenuItem(this), MyFrame_11__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_fileJMenu(this), MyFrame__uget_openJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_saveJMenuItem(this), jr_literal(&jls_f71e688777e6, "Save"))
	if (jexc != 0) {
		return 0
	}
	jm_addMouseListener_1__hO(MyFrame__uget_saveJMenuItem(this), MyFrame_12__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_fileJMenu(this), MyFrame__uget_saveJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_saveAsJMenuItem(this), jr_literal(&jls_5abb8df3c34e, "SaveAs"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_fileJMenu(this), MyFrame__uget_saveAsJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_exportJMenuItem1(this), jr_literal(&jls_2932e842d23f, "Export"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MyFrame__uget_exportJMenuItem1(this), MyFrame_13__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_fileJMenu(this), MyFrame__uget_exportJMenuItem1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_exitJMenuItem(this), jr_literal(&jls_be3f1ce41f53, "Exit"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MyFrame__uget_exitJMenuItem(this), MyFrame_14__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_fileJMenu(this), MyFrame__uget_exitJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_menuJMenuBar(this), MyFrame__uget_fileJMenu(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_viewJMenu(this), jr_literal(&jls_9156bb9b826f, "View"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_zoomInJMenuItem(this), jr_literal(&jls_c132143eede8, "Zoom In"))
	if (jexc != 0) {
		return 0
	}
	jm_addMouseListener_1__hO(MyFrame__uget_zoomInJMenuItem(this), MyFrame_15__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_viewJMenu(this), MyFrame__uget_zoomInJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_zoomOutJMenuItem(this), jr_literal(&jls_9b827ce495e2, "Zoom Out"))
	if (jexc != 0) {
		return 0
	}
	jm_addMouseListener_1__hO(MyFrame__uget_zoomOutJMenuItem(this), MyFrame_16__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_viewJMenu(this), MyFrame__uget_zoomOutJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_menuJMenuBar(this), MyFrame__uget_viewJMenu(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_objectJMenu(this), jr_literal(&jls_bfa1534199e6, "Objects"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_explodeAllJMenuItem(this), jr_literal(&jls_f3444c5eaa74, "Explode All"))
	if (jexc != 0) {
		return 0
	}
	jm_addMouseListener_1__hO(MyFrame__uget_explodeAllJMenuItem(this), MyFrame_17__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_objectJMenu(this), MyFrame__uget_explodeAllJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_menuJMenuBar(this), MyFrame__uget_objectJMenu(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_frameJMenu(this), jr_literal(&jls_ff4cfa83044f, "Frame"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MyFrame__uget_frameJMenu(this), MyFrame_18__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_previousFrameJMenuItem(this), jr_literal(&jls_905a2b00b689, "Previous"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_frameJMenu(this), MyFrame__uget_previousFrameJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_nextFrameJMenuItem(this), jgetf_NEXT(CommonLabels__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_frameJMenu(this), MyFrame__uget_nextFrameJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_removeJMenuItem(this), jr_literal(&jls_8bba1aa40202, "Remove"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_frameJMenu(this), MyFrame__uget_removeJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_copyJMenuItem1(this), jr_literal(&jls_f52eafa071a8, "Copy"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_frameJMenu(this), MyFrame__uget_copyJMenuItem1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_insertAfterJMenuItem(this), jr_literal(&jls_d09faa50b2a8, "Ins After"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_frameJMenu(this), MyFrame__uget_insertAfterJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_insertBeforeJMenuItem(this), jr_literal(&jls_154ff6c6a5d8, "Ins Before"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_frameJMenu(this), MyFrame__uget_insertBeforeJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_menuJMenuBar(this), MyFrame__uget_frameJMenu(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_generateJMenu(this), jr_literal(&jls_88d8fb5c552c, "Generate"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_centerJMenuItem(this), jr_literal(&jls_9a21ac60028e, "Center"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MyFrame__uget_centerJMenuItem(this), MyFrame_19__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_generateJMenu(this), MyFrame__uget_centerJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_autoDamageJMenuItem(this), jr_literal(&jls_b0fb3c18d520, "Damage"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_generateJMenu(this), MyFrame__uget_autoDamageJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_autoExplodeJMenuItem(this), jr_literal(&jls_bbd92b3b7632, "Explode"))
	if (jexc != 0) {
		return 0
	}
	jm_addMouseListener_1__hO(MyFrame__uget_autoExplodeJMenuItem(this), MyFrame_20__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_generateJMenu(this), MyFrame__uget_autoExplodeJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_autoGrowJMenuItem(this), jr_literal(&jls_65d687544d6b, "Grow"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_generateJMenu(this), MyFrame__uget_autoGrowJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_jMenuItem1(this), jr_literal(&jls_a520740d7070, "Mirror"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(MyFrame__uget_jMenuItem1(this), MyFrame_21__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_generateJMenu(this), MyFrame__uget_jMenuItem1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_autoRotateGenerationJMenuItem(this), jr_literal(&jls_13ca58ff1c8a, "Rotate"))
	if (jexc != 0) {
		return 0
	}
	jm_addMouseListener_1__hO(MyFrame__uget_autoRotateGenerationJMenuItem(this), MyFrame_22__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_generateJMenu(this), MyFrame__uget_autoRotateGenerationJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_autoSheildMenuItem(this), jr_literal(&jls_8cf38222b594, "Shield"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_generateJMenu(this), MyFrame__uget_autoSheildMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_autoShrinkJMenuItem(this), jr_literal(&jls_073fc3769422, "Shrink"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_generateJMenu(this), MyFrame__uget_autoShrinkJMenuItem(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_menuJMenuBar(this), MyFrame__uget_generateJMenu(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(MyFrame__uget_jMenu1(this), jr_literal(&jls_8c38e8325e3e, "Help"))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MyFrame__uget_menuJMenuBar(this), MyFrame__uget_jMenu1(this))
	if (jexc != 0) {
		return 0
	}
	MyFrame__u_setJMenuBar_1__hO(this, MyFrame__uget_menuJMenuBar(this))
	if (jexc != 0) {
		return 0
	}
	MyFrame__u_pack_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_explodeAllJMenuItemMousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		MyCanvasEventService__s_fire_1__hO(MyCanvasEvent__new_1(MyCanvasEventSource__new_2(MyCanvasEventService__sget_EXPLODE(), 0)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(MyFrame__uget_logUtil(this), jgetf_EXCEPTION(MyFrame__uget_commonStrings(this)), this, jr_literal(&jls_0b07323a06da, "explodeAllJMenuItemMousePressed"), l_e)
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
func MyFrame__m_autoExplodeJMenuItemMousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		MyCanvasEventService__s_fire_1__hO(MyCanvasEvent__new_1(MyCanvasEventSource__new_2(MyCanvasEventService__sget_AUTOEXPLODE(), 0)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(MyFrame__uget_logUtil(this), jgetf_EXCEPTION(MyFrame__uget_commonStrings(this)), this, jr_literal(&jls_3d5d690ed84a, "autoExplodeJMenuItemMousePressed"), l_e)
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
func MyFrame__m_stopJjButtonMousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_stop_0(jm_getSelectedWorkArea_0(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_playJButtonMousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_play_0(jm_getSelectedWorkArea_0(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_autoRotateGenerationJMenuItemMousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_setVisible_1__hZ(MyFrame__uget_rotateJDialog(this), 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_zoomOutJMenuItemMousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_changeZoom_1__hI(jm_getSelectedWorkArea_0(this), ((-1)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_zoomInJMenuItemMousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_changeZoom_1__hI(jm_getSelectedWorkArea_0(this), 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_openJMenuItemActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_openGraphics_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_exportJMenuItem1ActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_export_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_saveJMenuItemMousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_save_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_jTabbedPaneStateChanged_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_updateSelectedWorkArea_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_frameJMenuActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	return 0
	return 0
}
func MyFrame__m_exitJMenuItemActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	System__s_exit_1__hI(0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_newJMenuItemActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_newGraphics_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_fileJMenuActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	return 0
	return 0
}
func MyFrame__m_exitForm_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	System__s_exit_1__hI(0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_openJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_openGraphics_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_jButton2ActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_newGraphics_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_centerJMenuItemActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		MyCanvasEventService__s_fire_1__hO(MyCanvasEvent__new_1(MyCanvasEventSource__new_2(MyCanvasEventService__sget_CENTER(), 0)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(MyFrame__uget_logUtil(this), jgetf_EXCEPTION(MyFrame__uget_commonStrings(this)), this, jr_literal(&jls_eeadd2523c5f, "centerJMenuItemActionPerformed"), l_e)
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
func MyFrame__m_saveJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_save_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_jButton1ActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_export_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_jMenuItem1ActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		jm_autoMirror_0(jm_getSelectedWorkArea_0(this))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(MyFrame__uget_logUtil(this), jgetf_EXCEPTION(MyFrame__uget_commonStrings(this)), this, jr_literal(&jls_eeadd2523c5f, "centerJMenuItemActionPerformed"), l_e)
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
func MyFrame__m_onFiles_1__pA(this int64, p_files int64) int64 {
	var l_files int64 = p_files
	_ = l_files
	for {
		jm_putF_3__hSOS(MyFrame__uget_logUtil(this), jr_concat(jr_literal(&jls_14cb9c2ffadd, "Reading: "), jr_strOf(l_files)), this, jr_literal(&jls_1d3a1e17e9e1, "onFiles"))
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N92153 bool = true
			_ = jfirst_N92153
			for {
				if (!jfirst_N92153) {
					l_index = ji((l_index + 1))
				}
				jfirst_N92153 = false
				if (!jt(jb((l_index < jr_alen(l_files))))) {
					break
				}
				var l_document int64 = jm_createDocument_1__hO(DomHelper__s_getInstance_0(), jr_aget(l_files, l_index))
				_ = l_document
				if (jexc != 0) {
					break
				}
				var l_workAreaJPanel int64 = WorkAreaJPanel__new_2(WorkAreaDom__new_1(l_document), jm_getSize_0(this))
				_ = l_workAreaJPanel
				if (jexc != 0) {
					break
				}
				jm_setLayout_1__hO(l_workAreaJPanel, GridLayout__new_2(1, 1))
				if (jexc != 0) {
					break
				}
				jm_add_1__hO(this, l_workAreaJPanel)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		jm_setVisible_1__hZ(MyFrame__uget_fileJDialog(this), 0)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(MyFrame__uget_logUtil(this), jgetf_EXCEPTION(MyFrame__uget_commonStrings(this)), this, jr_literal(&jls_1d3a1e17e9e1, "onFiles"), l_e)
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
func MyFrame__m_newGraphics_0(this int64) int64 {
	for {
		var l_newName int64 = jr_concat(jr_literal(&jls_4906f9302422, "graphic"), jr_strOfLong(MyFrame__sget_numberOfWorkAreas()))
		_ = l_newName
		var l_dim int64 = jm_getSize_0(this)
		_ = l_dim
		if (jexc != 0) {
			break
		}
		var l_newDialog int64 = NewWorkAreaJDialog__new_4(this, 0, l_dim, l_newName)
		_ = l_newDialog
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(LOGGING__s_contains_1__hU(LOGGING__sget_MENUEVENT())) {
			jm_put_4__hSOSU(MyFrame__uget_guiLog(this), jgetf_EXCEPTION(MyFrame__uget_commonStrings(this)), this, jr_literal(&jls_46e43689aa49, "newJMenuItemActionPerformed"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_openGraphics_0(this int64) int64 {
	for {
		jm_putF_3__hSOS(MyFrame__uget_logUtil(this), jr_literal(&jls_86170c957bd7, "Starting"), this, jr_literal(&jls_b14dd3d0c3c9, "openImageJMenuItemActionPerformed"))
		if (jexc != 0) {
			break
		}
		jm_setVisible_1__hZ(MyFrame__uget_fileJDialog(this), 1)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(LOGGING__s_contains_1__hU(LOGGING__sget_MENUEVENT())) {
			jm_put_4__hSOSU(MyFrame__uget_guiLog(this), jgetf_EXCEPTION(MyFrame__uget_commonStrings(this)), this, jr_literal(&jls_23f2f712a248, "open"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_export_0(this int64) int64 {
	for {
		var l_workAreaJPanel int64 = jm_getSelectedComponent_0(MyFrame__uget_jTabbedPane(this))
		_ = l_workAreaJPanel
		if (jexc != 0) {
			break
		}
		var l_file int64 = File__new_1(jr_concat(jr_concat(jr_concat(MyFrame__uget_SAVE_PATH(this), jr_literal(&jls_bc35ab27cca2, "/")), jm_getName_0(l_workAreaJPanel)), MyFrame__uget_JAVAEXTENSION(this)))
		_ = l_file
		if (jexc != 0) {
			break
		}
		var l_document int64 = jm_toDocument_0(l_workAreaJPanel)
		_ = l_document
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(MyFrame__uget_logUtil(this), jr_concat(jr_literal(&jls_7ad0d605ffd4, "Export: "), jm_toString_1__hO(DomHelper__s_getInstance_0(), l_document)), this, jr_literal(&jls_1fd7e7ee43bb, "exportJMenuItem1ActionPerformed"))
		if (jexc != 0) {
			break
		}
		jm_export_3__hOSO(MyFrame__uget_xslHelper(this), l_file, jr_concat(jr_concat(MyFrame__sget_TEMPLATE_EXPORT_PATH(), jr_literal(&jls_bc35ab27cca2, "/")), MyFrame__uget_JAVA_TEMPLATE(this)), l_document)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(LOGGING__s_contains_1__hU(LOGGING__sget_MENUEVENT())) {
			jm_put_4__hSOSU(MyFrame__uget_guiLog(this), jgetf_EXCEPTION(MyFrame__uget_commonStrings(this)), this, jr_literal(&jls_48ebe764cff2, "export"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_save_0(this int64) int64 {
	for {
		var l_workAreaJPanel int64 = jm_getSelectedComponent_0(MyFrame__uget_jTabbedPane(this))
		_ = l_workAreaJPanel
		if (jexc != 0) {
			break
		}
		jm_save_2__hOU(DomHelper__s_getInstance_0(), File__new_1(jr_concat(jr_concat(jr_concat(MyFrame__uget_SAVE_PATH(this), jr_literal(&jls_bc35ab27cca2, "/")), jm_getName_0(l_workAreaJPanel)), MyFrame__uget_SAVEEXTENSION(this))), jm_toDocument_0(l_workAreaJPanel))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(LOGGING__s_contains_1__hU(LOGGING__sget_MENUEVENT())) {
			jm_put_4__hSOSU(MyFrame__uget_guiLog(this), jgetf_EXCEPTION(MyFrame__uget_commonStrings(this)), this, jgetf_SAVE(MyFrame__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_onHashMap_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_angleIncrementInteger int64 = jm_get_1__hU(l_hashMap, Integer__s_valueOf_1__hI(0))
	_ = l_angleIncrementInteger
	if (jexc != 0) {
		return 0
	}
	var l_totalRotationInteger int64 = jm_get_1__hU(l_hashMap, Integer__s_valueOf_1__hI(1))
	_ = l_totalRotationInteger
	if (jexc != 0) {
		return 0
	}
	jm_autoRotate_2__hII(jm_getSelectedWorkArea_0(this), jm_intValue_0(l_angleIncrementInteger), jm_intValue_0(l_totalRotationInteger))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_getSelectedWorkArea_0(this int64) int64 {
	return jm_getSelectedComponent_0(MyFrame__uget_jTabbedPane(this))
	return 0
	return 0
}
func MyFrame__m_updateSelectedWorkArea_0(this int64) int64 {
	var l_numberOfTabs int64 = jm_getTabCount_0(MyFrame__uget_jTabbedPane(this))
	_ = l_numberOfTabs
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N94496 bool = true
		_ = jfirst_N94496
		for {
			if (!jfirst_N94496) {
				l_index = ji((l_index + 1))
			}
			jfirst_N94496 = false
			if (!jt(jb((l_index < l_numberOfTabs)))) {
				break
			}
			var l_workAreaJPanel int64 = jm_getComponentAt_1__hI(MyFrame__uget_jTabbedPane(this), l_index)
			_ = l_workAreaJPanel
			if (jexc != 0) {
				break
			}
			jm_deselect_0(l_workAreaJPanel)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_workAreaJPanel int64 = jm_getSelectedComponent_0(MyFrame__uget_jTabbedPane(this))
	_ = l_workAreaJPanel
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_workAreaJPanel != 0))) {
		jm_select_0(l_workAreaJPanel)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func MyFrame__m_add_1__pO(this int64, p_newCanvasInterface int64) int64 {
	var l_newCanvasInterface int64 = p_newCanvasInterface
	_ = l_newCanvasInterface
	for {
		MyFrame__uset_numberOfWorkAreas(this, ji((MyFrame__uget_numberOfWorkAreas(this) + 1)))
		if jt(jb((MyFrame__uget_numberOfWorkAreas(this) == MyFrame__sget_MAXWORKAREAS()))) {
			jthrow(Exception__new_0())
			if (jexc != 0) {
				break
			}
		}
		jm_addTab_2__hSO(MyFrame__uget_jTabbedPane(this), jm_getName_0(l_newCanvasInterface), l_newCanvasInterface)
		if (jexc != 0) {
			break
		}
		jm_setSelectedComponent_1__hO(MyFrame__uget_jTabbedPane(this), l_newCanvasInterface)
		if (jexc != 0) {
			break
		}
		var l_animationThread int64 = Thread__new_1(l_newCanvasInterface)
		_ = l_animationThread
		if (jexc != 0) {
			break
		}
		jm_start_0(l_animationThread)
		if (jexc != 0) {
			break
		}
		jm_updateSelectedWorkArea_0(this)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(LOGGING__s_contains_1__hU(LOGGING__sget_GRAPHICSCREATION())) {
			jm_put_4__hSOSU(MyFrame__uget_guiLog(this), jgetf_EXCEPTION(MyFrame__uget_commonStrings(this)), this, jr_literal(&jls_00c4f03fddc9, "addNewCanvas"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_keyPressed_1__pO(this int64, p_keyEvent int64) int64 {
	var l_keyEvent int64 = p_keyEvent
	_ = l_keyEvent
	jm_keyPressed_1__hO(jm_getSelectedWorkArea_0(this), l_keyEvent)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MyFrame__m_keyReleased_1__pO(this int64, p_keyEvent int64) int64 {
	var l_keyEvent int64 = p_keyEvent
	_ = l_keyEvent
	return 0
	return 0
}
func MyFrame__m_keyTyped_1__pO(this int64, p_keyEvent int64) int64 {
	var l_keyEvent int64 = p_keyEvent
	_ = l_keyEvent
	return 0
	return 0
}
func MyFrame__s_main_1__pA(p_args int64) int64 {
	MyFrame__clinit()
	var l_args int64 = p_args
	_ = l_args
	for {
		AngleFactory__s_getInstance_0()
		if (jexc != 0) {
			break
		}
		jm_init_0(SmallIntegerSingletonFactory__s_getInstance_0())
		if (jexc != 0) {
			break
		}
		jm_show_0(MyFrame__new_0())
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_logUtil int64 = LogUtil__s_getInstance_0()
		_ = l_logUtil
		if (jexc != 0) {
			return 0
		}
		jm_put_4__hSNSU(l_logUtil, jgetf_EXCEPTION(CommonStrings__s_getInstance_0()), 0, jr_literal(&jls_08e92cfc3d7e, "main"), l_e)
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
// jclass MyFrame_1 extends WindowAdapter
// jfield MyFrame_1 jouter
// jouter MyFrame_1 MyFrame
func MyFrame_1__clinit() int64 {
	return 0
	return 0
}
func MyFrame_1__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_1__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_1, jsize_MyFrame_1)
	_ = this
	MyFrame_1__uset_jouter(this, p_jouter)
	WindowAdapter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_1__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_1__m_windowClosing_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_1__u_exitForm_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_2 extends ActionListener
// jfield MyFrame_2 jouter
// jouter MyFrame_2 MyFrame
func MyFrame_2__clinit() int64 {
	return 0
	return 0
}
func MyFrame_2__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_2__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_2, jsize_MyFrame_2)
	_ = this
	MyFrame_2__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_2__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_2__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_2__u_jButton2ActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_3 extends ActionListener
// jfield MyFrame_3 jouter
// jouter MyFrame_3 MyFrame
func MyFrame_3__clinit() int64 {
	return 0
	return 0
}
func MyFrame_3__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_3__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_3, jsize_MyFrame_3)
	_ = this
	MyFrame_3__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_3__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_3__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_3__u_saveJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_4 extends ActionListener
// jfield MyFrame_4 jouter
// jouter MyFrame_4 MyFrame
func MyFrame_4__clinit() int64 {
	return 0
	return 0
}
func MyFrame_4__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_4__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_4, jsize_MyFrame_4)
	_ = this
	MyFrame_4__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_4__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_4__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_4__u_jButton1ActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_5 extends ActionListener
// jfield MyFrame_5 jouter
// jouter MyFrame_5 MyFrame
func MyFrame_5__clinit() int64 {
	return 0
	return 0
}
func MyFrame_5__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_5__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_5, jsize_MyFrame_5)
	_ = this
	MyFrame_5__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_5__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_5__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_5__u_openJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_6 extends MouseAdapter
// jfield MyFrame_6 jouter
// jouter MyFrame_6 MyFrame
func MyFrame_6__clinit() int64 {
	return 0
	return 0
}
func MyFrame_6__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_6__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_6, jsize_MyFrame_6)
	_ = this
	MyFrame_6__uset_jouter(this, p_jouter)
	MouseAdapter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_6__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_6__m_mousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_6__u_playJButtonMousePressed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_7 extends MouseAdapter
// jfield MyFrame_7 jouter
// jouter MyFrame_7 MyFrame
func MyFrame_7__clinit() int64 {
	return 0
	return 0
}
func MyFrame_7__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_7__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_7, jsize_MyFrame_7)
	_ = this
	MyFrame_7__uset_jouter(this, p_jouter)
	MouseAdapter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_7__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_7__m_mousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_7__u_stopJjButtonMousePressed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_8 extends ChangeListener
// jfield MyFrame_8 jouter
// jouter MyFrame_8 MyFrame
func MyFrame_8__clinit() int64 {
	return 0
	return 0
}
func MyFrame_8__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_8__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_8, jsize_MyFrame_8)
	_ = this
	MyFrame_8__uset_jouter(this, p_jouter)
	ChangeListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_8__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_8__m_stateChanged_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_8__u_jTabbedPaneStateChanged_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_9 extends ActionListener
// jfield MyFrame_9 jouter
// jouter MyFrame_9 MyFrame
func MyFrame_9__clinit() int64 {
	return 0
	return 0
}
func MyFrame_9__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_9__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_9, jsize_MyFrame_9)
	_ = this
	MyFrame_9__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_9__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_9__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_9__u_fileJMenuActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_10 extends ActionListener
// jfield MyFrame_10 jouter
// jouter MyFrame_10 MyFrame
func MyFrame_10__clinit() int64 {
	return 0
	return 0
}
func MyFrame_10__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_10__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_10, jsize_MyFrame_10)
	_ = this
	MyFrame_10__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_10__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_10__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_10__u_newJMenuItemActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_11 extends ActionListener
// jfield MyFrame_11 jouter
// jouter MyFrame_11 MyFrame
func MyFrame_11__clinit() int64 {
	return 0
	return 0
}
func MyFrame_11__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_11__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_11, jsize_MyFrame_11)
	_ = this
	MyFrame_11__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_11__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_11__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_11__u_openJMenuItemActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_12 extends MouseAdapter
// jfield MyFrame_12 jouter
// jouter MyFrame_12 MyFrame
func MyFrame_12__clinit() int64 {
	return 0
	return 0
}
func MyFrame_12__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_12__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_12, jsize_MyFrame_12)
	_ = this
	MyFrame_12__uset_jouter(this, p_jouter)
	MouseAdapter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_12__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_12__m_mousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_12__u_saveJMenuItemMousePressed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_13 extends ActionListener
// jfield MyFrame_13 jouter
// jouter MyFrame_13 MyFrame
func MyFrame_13__clinit() int64 {
	return 0
	return 0
}
func MyFrame_13__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_13__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_13, jsize_MyFrame_13)
	_ = this
	MyFrame_13__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_13__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_13__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_13__u_exportJMenuItem1ActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_14 extends ActionListener
// jfield MyFrame_14 jouter
// jouter MyFrame_14 MyFrame
func MyFrame_14__clinit() int64 {
	return 0
	return 0
}
func MyFrame_14__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_14__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_14, jsize_MyFrame_14)
	_ = this
	MyFrame_14__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_14__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_14__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_14__u_exitJMenuItemActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_15 extends MouseAdapter
// jfield MyFrame_15 jouter
// jouter MyFrame_15 MyFrame
func MyFrame_15__clinit() int64 {
	return 0
	return 0
}
func MyFrame_15__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_15__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_15, jsize_MyFrame_15)
	_ = this
	MyFrame_15__uset_jouter(this, p_jouter)
	MouseAdapter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_15__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_15__m_mousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_15__u_zoomInJMenuItemMousePressed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_16 extends MouseAdapter
// jfield MyFrame_16 jouter
// jouter MyFrame_16 MyFrame
func MyFrame_16__clinit() int64 {
	return 0
	return 0
}
func MyFrame_16__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_16__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_16, jsize_MyFrame_16)
	_ = this
	MyFrame_16__uset_jouter(this, p_jouter)
	MouseAdapter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_16__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_16__m_mousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_16__u_zoomOutJMenuItemMousePressed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_17 extends MouseAdapter
// jfield MyFrame_17 jouter
// jouter MyFrame_17 MyFrame
func MyFrame_17__clinit() int64 {
	return 0
	return 0
}
func MyFrame_17__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_17__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_17, jsize_MyFrame_17)
	_ = this
	MyFrame_17__uset_jouter(this, p_jouter)
	MouseAdapter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_17__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_17__m_mousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_17__u_explodeAllJMenuItemMousePressed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_18 extends ActionListener
// jfield MyFrame_18 jouter
// jouter MyFrame_18 MyFrame
func MyFrame_18__clinit() int64 {
	return 0
	return 0
}
func MyFrame_18__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_18__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_18, jsize_MyFrame_18)
	_ = this
	MyFrame_18__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_18__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_18__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_18__u_frameJMenuActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_19 extends ActionListener
// jfield MyFrame_19 jouter
// jouter MyFrame_19 MyFrame
func MyFrame_19__clinit() int64 {
	return 0
	return 0
}
func MyFrame_19__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_19__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_19, jsize_MyFrame_19)
	_ = this
	MyFrame_19__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_19__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_19__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_19__u_centerJMenuItemActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_20 extends MouseAdapter
// jfield MyFrame_20 jouter
// jouter MyFrame_20 MyFrame
func MyFrame_20__clinit() int64 {
	return 0
	return 0
}
func MyFrame_20__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_20__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_20, jsize_MyFrame_20)
	_ = this
	MyFrame_20__uset_jouter(this, p_jouter)
	MouseAdapter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_20__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_20__m_mousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_20__u_autoExplodeJMenuItemMousePressed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_21 extends ActionListener
// jfield MyFrame_21 jouter
// jouter MyFrame_21 MyFrame
func MyFrame_21__clinit() int64 {
	return 0
	return 0
}
func MyFrame_21__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_21__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_21, jsize_MyFrame_21)
	_ = this
	MyFrame_21__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_21__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_21__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_21__u_jMenuItem1ActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MyFrame_22 extends MouseAdapter
// jfield MyFrame_22 jouter
// jouter MyFrame_22 MyFrame
func MyFrame_22__clinit() int64 {
	return 0
	return 0
}
func MyFrame_22__initFields(this int64) int64 {
	return 0
	return 0
}
func MyFrame_22__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_MyFrame_22, jsize_MyFrame_22)
	_ = this
	MyFrame_22__uset_jouter(this, p_jouter)
	MouseAdapter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MyFrame_22__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MyFrame_22__m_mousePressed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	MyFrame_22__u_autoRotateGenerationJMenuItemMousePressed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_2541643f1ca7 int64 = 0
var jls_db2d11f4cd1d int64 = 0
var jls_9e00613b0de0 int64 = 0
var jls_7bdfd6e0f959 int64 = 0
var jls_af355f206fe7 int64 = 0
var jls_719067b1dd4f int64 = 0
var jls_ea6694867861 int64 = 0
var jls_f71e688777e6 int64 = 0
var jls_2932e842d23f int64 = 0
var jls_e15497d58f30 int64 = 0
var jls_f52eafa071a8 int64 = 0
var jls_fe3478073c61 int64 = 0
var jls_b2fd1512f5f1 int64 = 0
var jls_a62d464f7d78 int64 = 0
var jls_73178674ec24 int64 = 0
var jls_5616fc942da8 int64 = 0
var jls_fdcb3abb537f int64 = 0
var jls_51360c16d096 int64 = 0
var jls_b1d675682928 int64 = 0
var jls_5abb8df3c34e int64 = 0
var jls_be3f1ce41f53 int64 = 0
var jls_9156bb9b826f int64 = 0
var jls_c132143eede8 int64 = 0
var jls_9b827ce495e2 int64 = 0
var jls_bfa1534199e6 int64 = 0
var jls_f3444c5eaa74 int64 = 0
var jls_ff4cfa83044f int64 = 0
var jls_905a2b00b689 int64 = 0
var jls_8bba1aa40202 int64 = 0
var jls_d09faa50b2a8 int64 = 0
var jls_154ff6c6a5d8 int64 = 0
var jls_88d8fb5c552c int64 = 0
var jls_9a21ac60028e int64 = 0
var jls_b0fb3c18d520 int64 = 0
var jls_bbd92b3b7632 int64 = 0
var jls_65d687544d6b int64 = 0
var jls_a520740d7070 int64 = 0
var jls_13ca58ff1c8a int64 = 0
var jls_8cf38222b594 int64 = 0
var jls_073fc3769422 int64 = 0
var jls_8c38e8325e3e int64 = 0
var jls_0b07323a06da int64 = 0
var jls_3d5d690ed84a int64 = 0
var jls_eeadd2523c5f int64 = 0
var jls_14cb9c2ffadd int64 = 0
var jls_1d3a1e17e9e1 int64 = 0
var jls_4906f9302422 int64 = 0
var jls_46e43689aa49 int64 = 0
var jls_86170c957bd7 int64 = 0
var jls_b14dd3d0c3c9 int64 = 0
var jls_23f2f712a248 int64 = 0
var jls_bc35ab27cca2 int64 = 0
var jls_7ad0d605ffd4 int64 = 0
var jls_1fd7e7ee43bb int64 = 0
var jls_48ebe764cff2 int64 = 0
var jls_00c4f03fddc9 int64 = 0
var jls_08e92cfc3d7e int64 = 0

