// Shared Test + Save Changes action bar for every agent tab (issue
// #31/#32), same idle|saving|saved|error / idle|testing|success|error
// status copy pattern already used throughout MediaServersSettings.tsx.
import inputStyles from '../TmdbApiKeySetting.module.css';
import type { SaveStatus, TestStatus } from './useNotificationAgent';
import styles from './AgentActions.module.css';

interface AgentActionsProps {
  saveStatus: SaveStatus;
  saveError: string | null;
  onSave: () => void;
  testStatus: TestStatus;
  testError: string | null;
  onTest: () => void;
  testDisabled?: boolean;
  testDisabledNote?: string;
}

export default function AgentActions({
  saveStatus,
  saveError,
  onSave,
  testStatus,
  testError,
  onTest,
  testDisabled = false,
  testDisabledNote,
}: AgentActionsProps) {
  return (
    <div className={styles.bar}>
      <button
        type="button"
        className={inputStyles.save}
        onClick={onTest}
        disabled={testDisabled || testStatus === 'testing' || saveStatus === 'saving'}
        title={testDisabled ? testDisabledNote : undefined}
      >
        {testStatus === 'testing' ? 'Sending…' : 'Test'}
      </button>
      <button type="button" className={inputStyles.save} onClick={onSave} disabled={saveStatus === 'saving'}>
        {saveStatus === 'saving' ? 'Saving…' : 'Save Changes'}
      </button>
      {saveStatus === 'saved' && <span className={`${inputStyles.status} ${inputStyles.statusSaved}`}>Notification settings saved successfully!</span>}
      {saveStatus === 'error' && (
        <span className={`${inputStyles.status} ${inputStyles.statusError}`}>{saveError ?? 'Notification settings failed to save.'}</span>
      )}
      {testStatus === 'success' && <span className={`${inputStyles.status} ${inputStyles.statusSaved}`}>Test notification sent!</span>}
      {testStatus === 'error' && (
        <span className={`${inputStyles.status} ${inputStyles.statusError}`}>{testError ?? 'Test notification failed to send.'}</span>
      )}
      {testDisabled && testDisabledNote && <span className={inputStyles.status}>{testDisabledNote}</span>}
    </div>
  );
}
