[**VK_NV_raw_access_chains**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_raw_access_chains.html) — device extension

## Description

This extension allows the use of the `SPV_NV_raw_access_chains` extension in SPIR-V shader modules. This enables SPIR-V producers to efficiently implement interfaces similar to Direct3D structured buffers and byte address buffers, allowing shaders compiled from an HLSL source to generate more efficient code.

## New SPIR-V Capabilities

- [RawAccessChainsNV](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-RawAccessChainsNV)
