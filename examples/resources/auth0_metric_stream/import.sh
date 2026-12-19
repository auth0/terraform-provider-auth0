# This resource can be imported by specifying the Metric Stream ID.
# The state of an imported stream has no api_key, since API never returns it.
#
# Example:
terraform import auth0_metric_stream.my_metric_stream "est_XXXXXXXXXXXXXXXXXXXXXX"
