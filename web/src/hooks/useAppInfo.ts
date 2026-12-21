import { useEffect, useState } from 'react';
import { DEFAULT_APP_INFO, fetchAppInfo, type AppInfo } from '../lib/appInfo';

const DEFAULT: AppInfo = DEFAULT_APP_INFO;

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
