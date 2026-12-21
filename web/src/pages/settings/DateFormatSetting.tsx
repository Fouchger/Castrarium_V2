import { useState } from 'react';
import { DATE_FORMATS, formatDate, getDateFormat, setDateFormat, type DateFormat } from '../../lib/dateFormat';

export default function DateFormatSetting() {
  const [value, setValue] = useState<DateFormat>(getDateFormat);
  const sample = new Date();

  return (
    <select
      aria-label="Date format"
      value={value}
      onChange={(e) => {
        const next = e.target.value as DateFormat;
        setValue(next);
        setDateFormat(next);
      }}
    >
      {DATE_FORMATS.map((f) => (
        <option key={f} value={f}>
          {formatDate(sample, f)}
        </option>
      ))}
    </select>
  );
}
