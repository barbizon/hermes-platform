import { useState } from 'react';
import { Field } from './Field';
import type { EnvVars, Config } from '../types';

type Props = {
  initialName: string;
  initialEnv: EnvVars;
  initialConfig: Config;
  /** when true, the name field is read-only (editing existing instance) */
  nameLocked?: boolean;
  submitLabel: string;
  onSubmit: (v: { name: string; env: EnvVars; config: Config }) => Promise<void>;
};

export function InstanceForm({
  initialName,
  initialEnv,
  initialConfig,
  nameLocked,
  submitLabel,
  onSubmit,
}: Props) {
  const [name, setName] = useState(initialName);
  const [env, setEnv] = useState<EnvVars>(initialEnv);
  const [cfg, setCfg] = useState<Config>(initialConfig);
  const [skillsStr, setSkillsStr] = useState(initialConfig.skills.join(', '));
  const [toolsetsStr, setToolsetsStr] = useState(initialConfig.disabledToolsets.join(', '));
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  const set = <K extends keyof EnvVars>(k: K) =>
    (e: React.ChangeEvent<HTMLInputElement>) =>
      setEnv((p) => ({ ...p, [k]: e.target.value }));

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr(null);
    setBusy(true);
    try {
      const finalCfg: Config = {
        ...cfg,
        skills: skillsStr.split(',').map((s) => s.trim()).filter(Boolean),
        disabledToolsets: toolsetsStr.split(',').map((s) => s.trim()).filter(Boolean),
      };
      await onSubmit({ name: name.trim(), env, config: finalCfg });
    } catch (e: unknown) {
      setErr(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <form onSubmit={submit}>
      {err && <div className="banner banner-bad">Error: {err}</div>}

      <h2>Identity</h2>
      <div className="card">
        <Field label="Instance name" required info="A short human label, e.g. 'support-bot'. Becomes part of the container name and the volume directory.">
          <input
            value={name}
            onChange={(e) => setName(e.target.value)}
            disabled={nameLocked}
            placeholder="support-bot"
            required
          />
        </Field>
      </div>

      <h2>OpenAI</h2>
      <div className="card">
        <Field
          label="OPENAI_API_KEY"
          required
          info={
            <>
              Create at <code>platform.openai.com/api-keys</code> → "Create new secret key". Starts with <code>sk-</code>.
            </>
          }
        >
          <input value={env.openaiApiKey} onChange={set('openaiApiKey')} placeholder="sk-..." required />
        </Field>
      </div>

      <h2>Slack (optional)</h2>
      <div className="card">
        <div className="muted" style={{ fontSize: 12, marginBottom: 12 }}>
          Leave blank if you only want to chat from the in-app dashboard. The
          gateway will log a "no messaging platforms enabled" warning, which
          is fine — the dashboard chat works without Slack.
        </div>
        <Field
          label="SLACK_BOT_TOKEN"
          info={
            <>
              In your Slack App at <code>api.slack.com/apps</code>: OAuth &amp; Permissions → "Install to Workspace" → copy the <strong>Bot User OAuth Token</strong>. Starts with <code>xoxb-</code>.
            </>
          }
        >
          <input value={env.slackBotToken} onChange={set('slackBotToken')} placeholder="xoxb-..." />
        </Field>
        <Field
          label="SLACK_APP_TOKEN"
          info={
            <>
              Slack App → Settings → Socket Mode → enable → generate App-Level Token with scope <code>connections:write</code>. Starts with <code>xapp-</code>.
            </>
          }
        >
          <input value={env.slackAppToken} onChange={set('slackAppToken')} placeholder="xapp-..." />
        </Field>
        <Field
          label="SLACK_ALLOWED_USERS"
          info={
            <>
              Comma-separated Slack member IDs allowed to talk to the bot. In Slack: profile → "More" → "Copy member ID". Looks like <code>U01ABC2DEF3</code>.
            </>
          }
        >
          <input value={env.slackAllowedUsers} onChange={set('slackAllowedUsers')} placeholder="U01ABC2DEF3,U02XYZ..." />
        </Field>
        <div className="grid-2">
          <Field
            label="SLACK_HOME_CHANNEL"
            info={
              <>
                The channel <em>ID</em> (not name). Right-click channel in Slack → "Copy link" → last URL segment. Looks like <code>C01XXXXXXXX</code>.
              </>
            }
          >
            <input value={env.slackHomeChannel} onChange={set('slackHomeChannel')} placeholder="C01XXXXXXXX" />
          </Field>
          <Field
            label="SLACK_HOME_CHANNEL_NAME"
            info="Plain channel name without the # prefix (e.g. 'support-ai')."
          >
            <input value={env.slackHomeChannelName} onChange={set('slackHomeChannelName')} placeholder="support-ai" />
          </Field>
        </div>
      </div>

      <h2>Coralogix (optional)</h2>
      <div className="card">
        <Field
          label="CORALOGIX_API_KEY"
          info={
            <>
              Coralogix → Data Flow → API Keys → create a DataPrime-scoped key. Required only if the <code>coralogix_logs</code> skill is enabled.
            </>
          }
        >
          <input value={env.coralogixApiKey} onChange={set('coralogixApiKey')} placeholder="..." />
        </Field>
        <Field
          label="CORALOGIX_ENDPOINT"
          info="Region-specific URL. EU: https://api.eu2.coralogix.com / US: https://api.coralogix.us"
        >
          <input value={env.coralogixEndpoint} onChange={set('coralogixEndpoint')} placeholder="https://api.eu2.coralogix.com" />
        </Field>
      </div>

      <h2>Company API (optional)</h2>
      <div className="card">
        <Field label="COMPANY_API_BASE_URL" info="Base URL of your internal company API. Used by the company_api skill.">
          <input value={env.companyApiBaseUrl} onChange={set('companyApiBaseUrl')} placeholder="https://..." />
        </Field>
        <Field label="COMPANY_API_TOKEN" info="Auth token for the company API. Get from your internal admin/IDP.">
          <input value={env.companyApiToken} onChange={set('companyApiToken')} placeholder="..." />
        </Field>
      </div>

      <h2>Ticket research (optional)</h2>
      <div className="card">
        <Field
          label="CODE_ROOT"
          info="Absolute path on the HOST containing your code repos. Skills that grep code will read this. Read-only mount."
        >
          <input value={env.codeRoot} onChange={set('codeRoot')} placeholder="/Users/me/Documents/go" />
        </Field>
      </div>

      <h2>Platform client (optional)</h2>
      <div className="card">
        <Field label="CONFIG_SERVER_URL" info="Used by the platform_client skill. Leave blank if not used.">
          <input value={env.configServerUrl} onChange={set('configServerUrl')} placeholder="https://..." />
        </Field>
        <Field label="JWT_SIGNING_KEY" info="HMAC signing key for the platform client JWT.">
          <input value={env.jwtSigningKey} onChange={set('jwtSigningKey')} placeholder="..." />
        </Field>
        <Field label="JWT_ISSUER" info="JWT 'iss' claim. Defaults to 'platform_client'.">
          <input value={env.jwtIssuer} onChange={set('jwtIssuer')} placeholder="platform_client" />
        </Field>
      </div>

      <h2>Zendesk (optional)</h2>
      <div className="card">
        <Field label="ZENDESK_BASE_URL" info="Your Zendesk URL, e.g. https://your-org.zendesk.com">
          <input value={env.zendeskBaseUrl} onChange={set('zendeskBaseUrl')} placeholder="https://your-org.zendesk.com" />
        </Field>
        <Field label="ZENDESK_EMAIL" info="Email associated with the Zendesk API token (the 'agent' user).">
          <input value={env.zendeskEmail} onChange={set('zendeskEmail')} placeholder="you@example.com" />
        </Field>
        <Field
          label="ZENDESK_API_TOKEN"
          info={
            <>
              Generate in Zendesk Admin → Apps &amp; Integrations → Zendesk API → API Tokens.
            </>
          }
        >
          <input value={env.zendeskApiToken} onChange={set('zendeskApiToken')} placeholder="..." />
        </Field>
      </div>

      <h2>Groove BO (optional)</h2>
      <div className="card">
        <Field label="GROOVE_BO_PROD_URL" info="Your Groove BO production URL.">
          <input value={env.grooveBoProdUrl} onChange={set('grooveBoProdUrl')} placeholder="https://..." />
        </Field>
        <Field label="GROOVE_BO_PROD_EMAIL" info="Email used to log in to Groove BO.">
          <input value={env.grooveBoProdEmail} onChange={set('grooveBoProdEmail')} placeholder="you@example.com" />
        </Field>
        <Field label="GROOVE_BO_PROD_PASSWORD" info="Groove BO password.">
          <input type="password" value={env.grooveBoProdPassword} onChange={set('grooveBoProdPassword')} placeholder="..." />
        </Field>
      </div>

      <h2>Hermes config</h2>
      <div className="card">
        <div className="grid-2">
          <Field
            label="Model"
            info={
              <>
                Hermes model id. For <code>openai-direct</code> use a real OpenAI model name: <code>gpt-4.1</code>, <code>gpt-4o</code>, <code>gpt-5</code>, etc.
              </>
            }
          >
            <input value={cfg.model} onChange={(e) => setCfg({ ...cfg, model: e.target.value })} />
          </Field>
          <Field
            label="Provider"
            info={
              <>
                Inference provider. <code>openai-direct</code> uses your <code>OPENAI_API_KEY</code> against api.openai.com — recommended for containerised bots. <code>openai-codex</code> uses ChatGPT OAuth (needs <code>hermes auth</code> inside the container or "Copy host auth.json" below).
              </>
            }
          >
            <select value={cfg.provider} onChange={(e) => setCfg({ ...cfg, provider: e.target.value })}>
              <option value="openai-direct">openai-direct (OpenAI API key)</option>
              <option value="auto">auto</option>
              <option value="openai-codex">openai-codex (ChatGPT OAuth)</option>
              <option value="nous">nous (Nous Portal)</option>
              <option value="anthropic">anthropic</option>
              <option value="openrouter">openrouter</option>
              <option value="google-gemini-cli">google-gemini-cli</option>
            </select>
          </Field>
          <Field label="Reasoning effort" info="Hermes reasoning effort: low / medium / high.">
            <select value={cfg.reasoningEffort} onChange={(e) => setCfg({ ...cfg, reasoningEffort: e.target.value })}>
              <option value="low">low</option>
              <option value="medium">medium</option>
              <option value="high">high</option>
            </select>
          </Field>
          <Field label="Max turns per investigation" info="Cap per investigation before the agent gives up.">
            <input
              type="number"
              value={cfg.maxTurns}
              onChange={(e) => setCfg({ ...cfg, maxTurns: parseInt(e.target.value || '0', 10) })}
            />
          </Field>
          <Field label="Memory char limit" info="Rolling MEMORY.md char limit (Hermes default ~2200).">
            <input
              type="number"
              value={cfg.memoryCharLimit}
              onChange={(e) => setCfg({ ...cfg, memoryCharLimit: parseInt(e.target.value || '0', 10) })}
            />
          </Field>
          <Field label="User char limit" info="Rolling USER.md char limit (Hermes default ~1375).">
            <input
              type="number"
              value={cfg.userCharLimit}
              onChange={(e) => setCfg({ ...cfg, userCharLimit: parseInt(e.target.value || '0', 10) })}
            />
          </Field>
        </div>
        <Field
          label="Skills bound to home channel (comma-separated)"
          info="Skill directory names under skills/ that the bot is allowed to invoke in #support channel."
        >
          <input value={skillsStr} onChange={(e) => setSkillsStr(e.target.value)} placeholder="coralogix_logs, remember" />
        </Field>
        <Field
          label="Disabled toolsets (comma-separated)"
          info="Hermes built-in toolsets to disable. Defaults disable everything except terminal."
        >
          <input value={toolsetsStr} onChange={(e) => setToolsetsStr(e.target.value)} />
        </Field>
        <Field
          label="Copy host auth.json on create"
          info={
            <>
              When checked, copies <code>~/.hermes/auth.json</code> from your Mac into this instance's volume so OAuth-based providers (openai-codex, nous, gemini-cli) work without re-logging in. Only applied at creation time.
            </>
          }
        >
          <label style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
            <input
              type="checkbox"
              checked={cfg.copyHostAuth}
              onChange={(e) => setCfg({ ...cfg, copyHostAuth: e.target.checked })}
              style={{ width: 'auto' }}
            />
            <span className="muted" style={{ fontSize: 12 }}>
              Copy <code>~/.hermes/auth.json</code> into this instance
            </span>
          </label>
        </Field>
      </div>

      <div className="btn-row" style={{ marginTop: 16 }}>
        <button className="btn btn-primary" type="submit" disabled={busy}>
          {busy ? 'Working…' : submitLabel}
        </button>
      </div>
    </form>
  );
}
