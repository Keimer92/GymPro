(async () => {
  const out = {};
  const svc = window.go?.gympro?.PrinterService;
  out.hasService = !!svc;
  if (!svc) return out;

  try {
    out.printers = await svc.GetPrinters();
  } catch (e) { out.printersError = String(e?.message ?? e); }

  try {
    const dataUrl = await svc.ReadFileAsBase64('D:/Mis Proyectos/Go + Wails v3/GymPro/build/windows/icon.ico');
    out.readFile = dataUrl.slice(0, 48) + '... len=' + dataUrl.length;
  } catch (e) { out.readFileError = String(e?.message ?? e); }

  try {
    await svc.ReadFileAsBase64('D:/no/existe.png');
    out.missingFile = 'NO DEVOLVIO ERROR';
  } catch (e) { out.missingFileError = String(e?.message ?? e); }

  const html = '<!DOCTYPE html><head><!--receipt_data:' + JSON.stringify({
    logo: '',
    settings: { gymName: 'MALPAISILLO GYM', headerText: 'RECIBO', address: 'Ferreteria Narvaez 2C. al Oeste.', phone: 'Tel.: 8624 - 2306', footerText: '¡Gracias por tu preferencia!' },
    data: { id: '0f9e8d7c-6b5a', memberId: '1234567890abcdef', memberName: 'José Peña', planName: 'Mensualidad', amount: 150, discount: 0, date: '2026-03-19T18:08:15', expiryDate: '2026-04-18', weight: 70.5 },
  }) + '--></head><body></body></html>';

  try {
    await svc.PrintReceiptHTML(html, 'NO_EXISTE_XYZ');
    out.printBogus = 'NO DEVOLVIO ERROR';
  } catch (e) { out.printBogusError = String(e?.message ?? e); }

  try {
    await svc.PrintReceiptHTML(html, '');
    out.printEmpty = 'NO DEVOLVIO ERROR';
  } catch (e) { out.printEmptyError = String(e?.message ?? e); }

  return out;
})()
