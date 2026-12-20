import config from './config.mjs';

const apiReference = {
  label: 'API Reference',
  items: [
    { label: 'alias', link: '/api/alias' },
    { label: 'app', link: '/api/app' },
    { label: 'config', link: '/api/config' },
    { label: 'domain', link: '/api/domain' },
    { label: 'errors', link: '/api/errors' },
    { label: 'flags', link: '/api/flags' },
    { label: 'index', link: '/api/index' },
    { label: 'ui', link: '/api/ui' },
    { label: 'utils', link: '/api/utils' },
    { label: 'workflow', link: '/api/workflow' },
    {
      label: 'Adapters',
      items: [],
    },
  ],
};

const sidebar = [
  { label: 'aliases', link: '/' },
  { label: 'Install', link: '/install' },
  { label: 'Commands', items: [
    { label: 'aliases', link: '/commands/aliases' },
    { label: 'add', link: '/commands/add' },
    { label: 'completion', link: '/commands/completion' },
    {
      label: 'config',
      items: [
        { label: 'config', link: '/commands/config' },
        { label: 'config init', link: '/commands/config-init' },
      ],
    },
    { label: 'delete', link: '/commands/delete' },
    { label: 'edit', link: '/commands/edit' },
    { label: 'import', link: '/commands/import' },
    { label: 'index', link: '/commands/index' },
    { label: 'list', link: '/commands/list' },
    { label: 'search', link: '/commands/search' },

  ] },
  { label: 'Configuration', link: '/configuration' },
];

const isProduction = process.env.NODE_ENV === 'production';
if (!isProduction) {
  sidebar.push(apiReference);
}

export default sidebar;
