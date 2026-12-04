package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

type page struct {
	doc  *html.Node
	path string
}

var errGUILogin = errors.New("GUI login failed")

func request(client *http.Client, base *url.URL, path string, values url.Values) (*page, error) {
	target := base.ResolveReference(&url.URL{Path: path})
	if strings.Contains(path, "?") {
		relative, err := url.Parse(path)
		if err != nil {
			return nil, err
		}
		target = base.ResolveReference(relative)
	}
	var response *http.Response
	var err error
	if values == nil {
		response, err = client.Get(target.String())
	} else {
		response, err = client.PostForm(target.String(), values)
	}
	if err != nil {
		return nil, fmt.Errorf("request GUI %s: %w", target.Path, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GUI %s returned HTTP %d", target.Path, response.StatusCode)
	}
	doc, err := html.Parse(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("parse GUI %s: %w", target.Path, err)
	}
	return &page{doc: doc, path: response.Request.URL.Path}, nil
}

func form(p *page) (url.Values, error) {
	values := url.Values{}
	gatherForm(p.doc, values)
	if values.Get("__csrf_magic") == "" {
		return nil, fmt.Errorf("GUI %s did not provide a CSRF token", p.path)
	}
	return values, nil
}

func bootstrap(client *http.Client, base *url.URL, password, source string) error {
	login, err := request(client, base, "/", nil)
	if err != nil {
		return err
	}
	fields, err := form(login)
	if err != nil {
		return err
	}
	loginValues := url.Values{
		"__csrf_magic": {fields.Get("__csrf_magic")}, "usernamefld": {"admin"},
		"passwordfld": {password}, "login": {"Sign In"},
	}
	loggedIn, err := request(client, base, "/", loginValues)
	if err != nil {
		return err
	}
	if hasInput(loggedIn.doc, "passwordfld") {
		return errGUILogin
	}
	if err := enableNexus(client, base); err != nil {
		return err
	}
	return addRule(client, base, source)
}

func bootstrapWithRetry(
	client *http.Client, base *url.URL, password, source string, wait func(time.Duration),
) error {
	for attempt := 0; ; attempt++ {
		err := bootstrap(client, base, password, source)
		if !errors.Is(err, errGUILogin) || attempt == 2 {
			return err
		}
		fmt.Println("GUI login rejected; waiting for appliance initialisation before retrying")
		wait(45 * time.Second)
	}
}

func enableNexus(client *http.Client, base *url.URL) error {
	const path = "/system_advanced_nexus.php"
	settings, err := request(client, base, path, nil)
	if err != nil {
		return err
	}
	if settings.path != path {
		return fmt.Errorf("Nexus settings redirected unexpectedly")
	}
	values, err := form(settings)
	if err != nil {
		return err
	}
	if !hasInput(settings.doc, "enable") || !hasInput(settings.doc, "https_port") {
		return fmt.Errorf("Nexus settings form is missing required fields")
	}
	if port := values.Get("https_port"); port != "" && port != "8443" {
		return fmt.Errorf("unexpected Nexus HTTPS port %q", port)
	}
	if _, enabled := values["enable"]; !enabled {
		values.Set("enable", "yes")
		values.Set("save", "Save")
		if _, err := request(client, base, path, values); err != nil {
			return err
		}
	}
	settings, err = request(client, base, path, nil)
	if err != nil {
		return err
	}
	values, err = form(settings)
	if err != nil {
		return err
	}
	if settings.path != path || values.Get("enable") == "" {
		return fmt.Errorf("Nexus enablement could not be verified")
	}
	return nil
}

func addRule(client *http.Client, base *url.URL, source string) error {
	const edit = "/firewall_rules_edit.php?if=wan"
	rule, err := request(client, base, edit, nil)
	if err != nil {
		return err
	}
	if rule.path != "/firewall_rules_edit.php" {
		return fmt.Errorf("firewall rule form redirected unexpectedly")
	}
	values, err := form(rule)
	if err != nil {
		return err
	}
	for key, value := range map[string]string{
		"type": "pass", "interface": "wan", "ipprotocol": "inet", "proto": "tcp",
		"srctype": "single", "src": source, "srcmask": "32", "dsttype": "(self)",
		"dstbeginport": "", "dstbeginport_cust": "8443", "dstendport": "", "dstendport_cust": "8443",
		"descr": "Private acceptance Nexus access", "save": "Save",
	} {
		values.Set(key, value)
	}
	return saveAndApplyRule(client, base, edit, values)
}

func saveAndApplyRule(client *http.Client, base *url.URL, edit string, values url.Values) error {
	saved, err := request(client, base, edit, values)
	if err != nil {
		return err
	}
	if saved.path != "/firewall_rules.php" {
		return fmt.Errorf("firewall rule was not saved")
	}
	values, err = form(saved)
	if err != nil {
		return err
	}
	values.Set("apply", "Apply Changes")
	applied, err := request(client, base, "/firewall_rules.php?if=wan", values)
	if err != nil {
		return err
	}
	if applied.path != "/firewall_rules.php" {
		return fmt.Errorf("firewall rule apply redirected unexpectedly")
	}
	return nil
}
