#include <gtk/gtk.h>
#include <webkit/webkit.h>
#include <stdlib.h>
#include <string.h>
#include "host.h"

extern void goNewsMessage(char *message);
extern void goNewsFocus(void);
extern void goNewsClose(void);
static WebKitWebView *view = NULL;
static const char *document = NULL;

static void message_received(WebKitUserContentManager *manager,JSCValue *value,gpointer data) {
    char *text = jsc_value_to_string(value);
    if (text) { goNewsMessage(text); g_free(text); }
}
static void focused(GObject *object,GParamSpec *spec,gpointer data) {
    if (gtk_window_is_active(GTK_WINDOW(object))) goNewsFocus();
}
static gboolean close_requested(GtkWindow *window,gpointer data) {
    view = NULL;
    goNewsClose();
    return FALSE;
}
static gboolean decide_policy(WebKitWebView *webview,WebKitPolicyDecision *decision,WebKitPolicyDecisionType type,gpointer data) {
    if(type == WEBKIT_POLICY_DECISION_TYPE_NAVIGATION_ACTION || type == WEBKIT_POLICY_DECISION_TYPE_NEW_WINDOW_ACTION) {
        WebKitNavigationAction *action = webkit_navigation_policy_decision_get_navigation_action(WEBKIT_NAVIGATION_POLICY_DECISION(decision));
        WebKitURIRequest *request = webkit_navigation_action_get_request(action);
        const char *uri = webkit_uri_request_get_uri(request);
        if(uri && (g_str_has_prefix(uri,"http:") || g_str_has_prefix(uri,"https:") || g_str_has_prefix(uri,"file:"))) {
            webkit_policy_decision_ignore(decision);
            return TRUE;
        }
    }
    return FALSE;
}
static void activate(GtkApplication *app,gpointer data) {
    GtkWidget *window = gtk_application_window_new(app);
    gtk_window_set_title(GTK_WINDOW(window),"Mi Noticiero");
    gtk_window_set_default_size(GTK_WINDOW(window),1280,820);
    gtk_widget_set_size_request(window,760,600);
    gtk_window_set_icon_name(GTK_WINDOW(window),"mi-noticiero");
    GtkWidget *webview = webkit_web_view_new();
    view = WEBKIT_WEB_VIEW(webview);
    WebKitSettings *settings = webkit_web_view_get_settings(view);
    webkit_settings_set_enable_developer_extras(settings,FALSE);
    WebKitUserContentManager *manager = webkit_web_view_get_user_content_manager(view);
    g_signal_connect(manager,"script-message-received::native",G_CALLBACK(message_received),NULL);
    webkit_user_content_manager_register_script_message_handler(manager,"native",NULL);
    g_signal_connect(view,"decide-policy",G_CALLBACK(decide_policy),NULL);
    g_signal_connect(window,"notify::is-active",G_CALLBACK(focused),NULL);
    g_signal_connect(window,"close-request",G_CALLBACK(close_requested),NULL);
    gtk_window_set_child(GTK_WINDOW(window),webview);
    webkit_web_view_load_html(view,document,"about:blank");
    gtk_window_present(GTK_WINDOW(window));
}
static gboolean deliver_on_main(gpointer data) {
    char *javascript = data;
    if(view) webkit_web_view_evaluate_javascript(view,javascript,-1,NULL,NULL,NULL,NULL,NULL);
    g_free(javascript);
    return G_SOURCE_REMOVE;
}
void news_deliver(const char *javascript) { g_idle_add(deliver_on_main,g_strdup(javascript)); }
int news_run(const char *html) {
    if(!gtk_init_check()) return 2;
    document = html;
    GtkApplication *app = gtk_application_new("local.mi_noticiero",G_APPLICATION_NON_UNIQUE);
    g_signal_connect(app,"activate",G_CALLBACK(activate),NULL);
    int code = g_application_run(G_APPLICATION(app),0,NULL);
    view = NULL;
    g_object_unref(app);
    return code;
}
