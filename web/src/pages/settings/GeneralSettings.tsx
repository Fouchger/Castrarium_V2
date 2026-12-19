import PageHeading from '../../components/Layout/PageHeading';
import ThemeSetting from './ThemeSetting';

export default function GeneralSettings() {
  return (
    <div>
      <PageHeading scope="Settings" title="General" />
      <ThemeSetting />
    </div>
  );
}
