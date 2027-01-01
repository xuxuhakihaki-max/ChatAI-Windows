@echo off
setlocal
echo ChatAI - Optional NVIDIA CUDA 12.4 for Windows x64
echo Close ChatAI first. Downloads 784 MB from github.com/ggml-org/llama.cpp.
echo Requires 2 GB free space. No system driver changes or admin login.
echo ChatAI works without this step using bundled Vulkan or CPU.
choice /c YN /n /m "Download and verify CUDA now? [Y/N] "
if errorlevel 2 exit /b
if not errorlevel 1 exit /b
echo Please wait for the ChatAI confirmation window...
start "" /wait "%~dp0ChatAI.exe" --install-cuda
