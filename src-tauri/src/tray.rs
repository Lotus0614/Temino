use std::sync::atomic::Ordering;

use tauri::{
    AppHandle, Manager, Runtime,
    menu::{Menu, MenuItem},
    tray::TrayIconBuilder,
};

use crate::AppState;

pub fn install<R: Runtime>(app: &AppHandle<R>) -> tauri::Result<()> {
    let show = MenuItem::with_id(app, "show", "显示 Temino", true, None::<&str>)?;
    let stop_all = MenuItem::with_id(app, "stop-all", "停止全部应用", true, None::<&str>)?;
    let quit = MenuItem::with_id(app, "quit", "停止全部并退出", true, None::<&str>)?;
    let menu = Menu::with_items(app, &[&show, &stop_all, &quit])?;

    let mut builder = TrayIconBuilder::new();
    if let Some(icon) = app.default_window_icon() {
        builder = builder.icon(icon.clone());
    }
    builder
        .menu(&menu)
        .show_menu_on_left_click(false)
        .on_tray_icon_event(|tray, event| {
            if matches!(
                event,
                tauri::tray::TrayIconEvent::Click {
                    button: tauri::tray::MouseButton::Left,
                    ..
                }
            ) {
                show_main(tray.app_handle());
            }
        })
        .on_menu_event(|app, event| match event.id().as_ref() {
            "show" => show_main(app),
            "stop-all" => {
                let manager = app.state::<AppState>().processes.clone();
                tauri::async_runtime::spawn(async move {
                    manager.stop_all().await;
                });
            }
            "quit" => {
                let state = app.state::<AppState>();
                state.quitting.store(true, Ordering::Release);
                let manager = state.processes.clone();
                let handle = app.clone();
                tauri::async_runtime::spawn(async move {
                    manager.stop_all().await;
                    handle.exit(0);
                });
            }
            _ => {}
        })
        .build(app)?;
    Ok(())
}

fn show_main<R: Runtime>(app: &AppHandle<R>) {
    if let Some(window) = app.get_webview_window("main") {
        let _ = window.show();
        let _ = window.set_focus();
    }
}
