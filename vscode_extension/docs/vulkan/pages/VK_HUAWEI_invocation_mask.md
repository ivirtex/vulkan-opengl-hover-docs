[**VK_HUAWEI_invocation_mask**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_HUAWEI_invocation_mask.html) — device extension

## Description

The rays to trace may be sparse in some use cases. For example, the scene only have a few regions to reflect. Providing an invocation mask image to the ray tracing commands could potentially give the hardware the hint to do certain optimization without invoking an additional pass to compact the ray buffer.

## New Commands

- [vkCmdBindInvocationMaskHUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindInvocationMaskHUAWEI.html)

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceInvocationMaskFeaturesHUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceInvocationMaskFeaturesHUAWEI.html)

## New Enum Constants

- `VK_HUAWEI_INVOCATION_MASK_EXTENSION_NAME`
- `VK_HUAWEI_INVOCATION_MASK_SPEC_VERSION`
- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_INVOCATION\_MASK\_READ\_BIT\_HUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html):

  - [VK\_IMAGE\_USAGE\_INVOCATION\_MASK\_BIT\_HUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
- Extending [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html):

  - [VK\_PIPELINE\_STAGE\_2\_INVOCATION\_MASK\_BIT\_HUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_INVOCATION\_MASK\_FEATURES\_HUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Examples

RT mask is updated before each traceRay.

Step 1. Generate InvocationMask.

```c
//the rt mask image bind as color attachment in the fragment shader
Layout(location = 2) out vec4 outRTmask
vec4 mask = vec4(x,x,x,x);
outRTmask = mask;
```

Step 2. traceRay with InvocationMask

```c
vkCmdBindPipeline(
    commandBuffers[imageIndex],
    VK_PIPELINE_BIND_POINT_RAY_TRACING_KHR, m_rtPipeline);
    vkCmdBindDescriptorSets(commandBuffers[imageIndex],
    VK_PIPELINE_BIND_POINT_RAY_TRACING_NV,
    m_rtPipelineLayout, 0, 1, &m_rtDescriptorSet,
    0, nullptr);

vkCmdBindInvocationMaskHUAWEI(
    commandBuffers[imageIndex],
    InvocationMaskimageView,
    InvocationMaskimageLayout);
    vkCmdTraceRaysKHR(commandBuffers[imageIndex],
    pRaygenShaderBindingTable,
    pMissShaderBindingTable,
    swapChainExtent.width,
    swapChainExtent.height, 1);
```
