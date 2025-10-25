let id = {{ .Values.id }};

function bluTrvCall(method, callback, params) {
  if (!params)
    params = { id: 0 };
  Shelly.call(
    'BluTrv.Call',
    {
      id: id,
      method: method,
      params: params,
    },
    callback,
  );
}

function stopCallback(result, error_code) {
  if (error_code !== 0 || result.boost !== undefined)
    return;
  console.log('Stopping boost', id);
  bluTrvCall('TRV.SetTarget', null, { id: 0, target_C: result.target_C + 0.1 });
  bluTrvCall('TRV.SetTarget', null, { id: 0, target_C: result.target_C });
  Shelly.call('Script.Stop', {id: Shelly.getCurrentScriptId()});
}

Shelly.addStatusHandler(
  function (event) {
    if (event.name !== 'blutrv' || event.id !== id) return;
    bluTrvCall('TRV.GetStatus', stopCallback);
  },
);

console.log('Starting boost', id);
bluTrvCall('TRV.SetBoost');
