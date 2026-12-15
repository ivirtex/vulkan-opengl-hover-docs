[**VK_QCOM_elapsed_timer_query**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_elapsed_timer_query.html) — device extension

## Description

This extension adds a new query type to write out the elapsed time between a set of commands, providing similar functionality to `GL_ARB_timer_query`.

There is no existing solution on tilers for measuring commands inside render pass instances, as comparing query timestamps will not give valid results.

This extension, solves the issue by adding a new query type that can be used to measure time between a begin and end query and works inside render pass instances. The implementation is responsible for accumulating the correct elapsed time for the commands across all tiles.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceElapsedTimerQueryFeaturesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceElapsedTimerQueryFeaturesQCOM.html)

## New Enum Constants

- `VK_QCOM_ELAPSED_TIMER_QUERY_EXTENSION_NAME`
- `VK_QCOM_ELAPSED_TIMER_QUERY_SPEC_VERSION`
- Extending [VkQueryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html):

  - [VK\_QUERY\_TYPE\_TIME\_ELAPSED\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_ELAPSED\_TIMER\_QUERY\_FEATURES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
