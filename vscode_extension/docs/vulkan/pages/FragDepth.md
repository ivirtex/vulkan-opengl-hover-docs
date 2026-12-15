[**FragDepth**](https://docs.vulkan.org/refpages/latest/refpages/source/FragDepth.html) — Application-specified depth for depth testing

## Description

`FragDepth`

To have a shader supply a fragment-depth value, the shader **must** declare the `DepthReplacing` execution mode. Such a shader’s fragment-depth value will come from the variable decorated with the `FragDepth` built-in decoration.

This value will be used for any subsequent depth testing performed by the implementation or writes to the depth attachment. See [fragment shader depth replacement](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-shader-depthreplacement) for details.

### Valid Usage

- The `FragDepth` decoration **must** be used only within the `Fragment` `Execution` `Model`
- The variable decorated with `FragDepth` **must** be declared using the `Output` `Storage` `Class`
- The variable decorated with `FragDepth` **must** be declared as a scalar 32-bit floating-point value
- If the shader dynamically writes to the variable decorated with `FragDepth`, the `DepthReplacing` `Execution` `Mode` **must** be declared
