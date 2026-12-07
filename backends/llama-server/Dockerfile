FROM ghcr.io/ggml-org/llama.cpp:server

# 0.0.0.0 so Docker's port mapping can reach the server
CMD ["-hf", "unsloth/Qwen3-1.7B-GGUF:Q4_K_M", \
     "--host", "0.0.0.0", \
     "--port", "8080", \
     "--parallel", "4", \
     "--ctx-size", "16384", \
     "--metrics"]
