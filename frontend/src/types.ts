export interface Instance {
  id: string;
  name: string;
  containerId: string;
  chatPort: number;
  createdAt: string;
  updatedAt: string;
}

export interface EnvVars {
  openaiApiKey: string;
  slackBotToken: string;
  slackAppToken: string;
  slackAllowedUsers: string;
  slackHomeChannel: string;
  slackHomeChannelName: string;
  coralogixApiKey: string;
  coralogixEndpoint: string;
  companyApiBaseUrl: string;
  companyApiToken: string;
  codeRoot: string;
  configServerUrl: string;
  jwtSigningKey: string;
  jwtIssuer: string;
  zendeskBaseUrl: string;
  zendeskEmail: string;
  zendeskApiToken: string;
  grooveBoProdUrl: string;
  grooveBoProdEmail: string;
  grooveBoProdPassword: string;
}

export interface Config {
  model: string;
  provider: string;
  reasoningEffort: string;
  maxTurns: number;
  memoryCharLimit: number;
  userCharLimit: number;
  skills: string[];
  disabledToolsets: string[];
  copyHostAuth: boolean;
}

export interface InstanceDetail extends Instance {
  env: EnvVars;
  config: Config;
  status: string;
}

export function emptyEnv(): EnvVars {
  return {
    openaiApiKey: '',
    slackBotToken: '',
    slackAppToken: '',
    slackAllowedUsers: '',
    slackHomeChannel: '',
    slackHomeChannelName: '',
    coralogixApiKey: '',
    coralogixEndpoint: 'https://api.eu2.coralogix.com',
    companyApiBaseUrl: '',
    companyApiToken: '',
    codeRoot: '',
    configServerUrl: '',
    jwtSigningKey: '',
    jwtIssuer: 'platform_client',
    zendeskBaseUrl: '',
    zendeskEmail: '',
    zendeskApiToken: '',
    grooveBoProdUrl: '',
    grooveBoProdEmail: '',
    grooveBoProdPassword: '',
  };
}

export function defaultConfig(): Config {
  return {
    model: 'gpt-4.1',
    provider: 'openai-direct',
    reasoningEffort: 'medium',
    maxTurns: 30,
    memoryCharLimit: 2200,
    userCharLimit: 1375,
    skills: ['coralogix_logs', 'remember'],
    disabledToolsets: ['browser', 'web_search', 'code_execution', 'shell', 'filesystem'],
    copyHostAuth: false,
  };
}
