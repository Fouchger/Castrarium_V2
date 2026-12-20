import { useEffect, useState } from 'react';
import { fetchAppInfo, type AppInfo } from '../lib/appInfo';

const DEFAULT: AppInfo = { appTitle: 'Castrarium' };

export default function useAppInfo(): AppInfo {
  const [info, setInfo] = useState<AppInfo>(DEFAULT);

  useEffect(() => {
    fetchAppInfo().then((data) => {
      setInfo(data);
      document.title = data.appTitle;
    });
  }, []);

  return info;
}
