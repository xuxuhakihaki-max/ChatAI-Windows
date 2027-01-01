// This panel only uses the current launcher's in-memory diagnostic report.
function chooseLocalModels(models, plan) {
  const order = plan === "core" ? ["mini","four","pro","nova"] : ["mini","pro"];
  const items = order.filter(id => plan === "core" || plan === "both" || id === plan)
    .map(id => models.find(m=>m.id===id)).filter(Boolean);
  return {present:items.filter(m=>m.Ready),missing:items.filter(m=>!m.Ready)};
}

// Allowlist exported fields, so future status fields remain private by default.
function exportMeasurement(report) {
  if (!report || report.Phase === "running") return null;
  const {Version, Platform, Started, Finished, Phase, Message} = report;
  const Rows = report.Rows.map(row=>{
    const {ID, Model, Phase, Device, Notice, Problem, Released} = row;
    const Cards = (row.Cards || []).map(({Index,Name,TotalMiB,BeforeMiB,LoadedMiB,SampleMaxMiB,Samples})=>
      ({Index,Name,TotalMiB,BeforeMiB,LoadedMiB,SampleMaxMiB,Samples}));
    const value = n => Number.isFinite(n) && n > 0 ? n : null;
    return {ID, Model, Phase, Device, Notice, Problem, Released, Cards,
      ReadyMS:value(row.ReadyMS),RequestMS:value(row.RequestMS),
      CompletionTokens:value(row.CompletionTokens),GenerationTPS:value(row.GenerationTPS),
      EndToEndTPS:value(row.EndToEndTPS)};
  });
  return JSON.stringify({Version,Platform,Started,Finished,Phase,Message,Rows,
    Method:"Một câu hỏi mẫu, tối đa 64 token, tự động chọn thiết bị. Tốc độ sinh từ bộ chạy. Tốc độ cả lượt gồm xử lý đầu vào và nhận câu trả lời.",
    VRAM:"MiB toàn card NVIDIA, gồm cả ứng dụng khác. Lấy mẫu khi nạp xong và mỗi giây trong lúc sinh. null hoặc mảng trống là thiếu dữ liệu.",
  },null,2);
}

if (typeof module !== "undefined") module.exports={chooseLocalModels,exportMeasurement};
const machineCheck = typeof document === "undefined" ? null : (() => {
  const el = id => document.getElementById("check" + (id ? "-" + id : ""));
  const panel = el(""), button = el("run"), choose = el("plan");
  let latest, models = [], phase, online = false, working = false, stamp;
  const running = () => latest?.Phase === "running";
  const available = () => phase === "idle" || phase === "error";
  const fmt = (n, suffix) => Number.isFinite(n) ? n.toLocaleString("vi-VN",{maximumFractionDigits:2})+" "+suffix : "—";
  const seconds = n => n > 0 ? fmt(n / 1000, "giây") : "—";
  const rate = n => n > 0 ? fmt(n,"token/s") : "Chưa có số đo";
  const label = {queued:"Đang chờ", loading:"Đang nạp", measuring:"Đang đo", ok:"Đã đo", missing:"Thiếu tệp", cancelled:"Đã dừng", error:"Gặp lỗi"};
  function add(parent, tag, value, className="") {
    const e = document.createElement(tag);
    if (value) e.textContent = value;
    if (className) e.className = className;
    parent.append(e);
    return e;
  }
  function card(row) {
    const box = document.createElement("article");
    const h = add(box,"div","","check-line");
    add(h,"strong",row.Model);
    add(h,"span",label[row.Phase]||"Chưa rõ","flag "+row.Phase);
    if (row.Device) add(box,"div",row.Device+(row.Released?" · Đã dừng mô hình":""),"chip-device");
    if (row.Notice) add(box,"p",row.Notice,"chip-notice");
    if (row.Problem) add(box,"p",row.Problem,"chip-problem");
    if (row.Phase === "ok") {
      const list = add(box,"dl");
      const metric = (k,v) => {add(list,"dt",k);add(list,"dd",v)};
      metric("Chuẩn bị",seconds(row.ReadyMS));
      metric("Tốc độ sinh",rate(row.GenerationTPS));
      metric("Tốc độ cả lượt",rate(row.EndToEndTPS));
      metric("Câu trả lời",fmt(row.CompletionTokens,"token")+" · "+seconds(row.RequestMS));
      if (!row.Cards?.length) metric("VRAM","Chưa có số đo");
      for (const gpu of row.Cards || []) {
        add(box,"strong",gpu.Name+" · "+fmt(gpu.TotalMiB,"MiB"),"card-name");
        add(box,"div","VRAM toàn card trước khi nạp "+fmt(gpu.BeforeMiB,"MiB")+" · Sau khi nạp "+fmt(gpu.LoadedMiB,"MiB")+(gpu.Samples?" · Cao nhất sau khi nạp "+fmt(gpu.SampleMaxMiB,"MiB")+" ("+gpu.Samples+" mẫu)":" · Thiếu số đo sau khi nạp"),"card-memory");
      }
    }
    return box;
  }
  function refresh() {
    const {present,missing}=chooseLocalModels(models,choose.value);
    el("availability").hidden = running();
    el("availability").textContent = missing.length
      ? "Chưa đủ tệp của "+missing.map(m=>m.name).join(", ")+". "+(present.length?"Sẽ bỏ qua phần thiếu. ":"Chọn Tải và mở ở màn hình chính, sau đó dừng mô hình để đo. ")+"Bài đo không tải thêm tệp."
      : "Tệp đã đủ dung lượng. ChatAI sẽ kiểm tra mã SHA-256 trước khi nạp.";
    el("open").disabled = working || !online || !available();
    el("open").querySelector("span").textContent = running() ? "Đang đo…" : latest ? "Xem kết quả đo" : "Kiểm tra máy";
    choose.disabled = working || running();
    button.disabled = working || !online || !available() || (!running() && !present.length);
    button.textContent = working ? "Đang xử lý…" : running() ? "Dừng đo" : latest ? "Đo lại" : "Bắt đầu đo";
    button.classList.toggle("cancel",Boolean(running()));
    el("save").hidden = !latest || running();
    el("info").textContent = !online ? "Mất kết nối với ChatAI. Kết quả đang hiển thị có thể chưa đầy đủ."
      : !available() ? "Dừng mô hình đang dùng trước khi đo."
      : latest?.Message || "";
    const key = JSON.stringify(latest?.Rows);
    if (key !== stamp) {
      el("results").replaceChildren(...(latest?.Rows || []).map(card));
      stamp = key;
    }
  }
  function issue(message) {
    el("issue").textContent=message;
    el("issue").hidden=!message;
  }
  function open() {
    refresh();
    if (!panel.open) panel.showModal();
  }
  function sync(state,entries,report) {
    models=entries;
    phase=state.Phase;
    online=true;
    if (!working) {
      if (report && latest?.RunID!==report.RunID) choose.value=report.Rows.length===4?"core":report.Rows.length===2?"both":report.Rows[0].ID;
      latest=report;
    }
    refresh();
    return running();
  }
  el("open").onclick=open;
  el("close").onclick=()=>panel.close();
  choose.onchange=refresh;
  button.onclick=async()=>{
    if (working || button.disabled) return;
    if (latest && !running() && !confirm("Đo lại sẽ thay báo cáo trong phiên này. Tiếp tục?")) return;
    working=true;
    issue("");
    refresh();
    try {
      if (running()) await api("check/cancel",{RunID:latest.RunID});
      else latest=await api("check",{ID:choose.value});
    } catch (e) {
      issue(e.message || "Không thực hiện được yêu cầu.");
    } finally {
      working=false;
      refresh();
      update();
    }
  };
  el("save").onclick=()=>{
    if (!latest || running()) return;
    const json=exportMeasurement(latest);
    const link=document.createElement("a");
    link.href=URL.createObjectURL(new Blob([json],{type:"application/json"}));
    link.download="ChatAI-do-may-"+latest.Started.slice(0,19).replace(/:/g,"-")+".json";
    document.body.append(link);
    link.click();
    link.remove();
    setTimeout(()=>URL.revokeObjectURL(link.href),5000);
  };
  return {open, sync, running, pending:()=>working, last:()=>latest,disconnected(){online=false;refresh()}};
})();
