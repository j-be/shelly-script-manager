let id = {{ .Values.id }};
let componentName = '{{ index .VirtualComponents .Values.componentName }}';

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

function clearBoostWorkaround() {
  let targetC = Shelly.getComponentStatus('blutrv:200').target_C;
  console.log('Stopping boost workaround', id, targetC);
  bluTrvCall(
    'TRV.SetTarget',
    function () {
      bluTrvCall('TRV.SetTarget', null, { id: 0, target_C: targetC });
    },
    { id: 0, target_C: targetC + 0.1 });
}

function resetSettingTo() {
  console.log('Done');
  settingTo = null;
};

let component = Virtual.getHandle(componentName);
let settingTo = null;

component.on('change', function (event) {
  if (settingTo === event.value) {
    return;
  }

  if (event.value) {
    console.log('Starting boost', id);
    settingTo = true;
    bluTrvCall('TRV.SetBoost');
  } else {
    console.log('Stopping boost', id);
    settingTo = false;
    bluTrvCall('TRV.ClearBoost', clearBoostWorkaround);
  }
});

Shelly.addStatusHandler(
  function (event) {
    if (event.name !== 'blutrv' || event.id !== id) return;

    bluTrvCall('TRV.GetStatus', function (result, error_code) {
      if (error_code !== 0) return;
      boost = !!result.boost;

      if (settingTo === boost) {
        resetSettingTo();
        return;
      }
      if (boost !== component.getValue()) {
        component.setValue(!!result.boost);
      }
    });
  },
);
